package okf

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestMCPBoundBundleToolSchemas(t *testing.T) {
	bound := &mcpServer{bundleOnly: true}
	for _, tool := range bound.toolDefinitions() {
		if tool["name"] == "okf_search" {
			props := tool["inputSchema"].(map[string]any)["properties"].(map[string]any)
			if got := props["scope"].(map[string]any)["enum"]; !reflect.DeepEqual(got, []string{"project"}) {
				t.Fatalf("隔离服务暴露了跨层或已移除 scope: %+v", got)
			}
		}
	}
	for _, tool := range GetMCPTools() {
		if tool["name"] == "okf_search" {
			props := tool["inputSchema"].(map[string]any)["properties"].(map[string]any)
			if len(props["scope"].(map[string]any)["enum"].([]any)) != 5 {
				t.Fatal("隔离服务修改了共享工具定义")
			}
		}
	}
}

// 使用真实临时知识库，验证显式 MCP 根目录不会被多层读取绕过。
func TestMCPBoundBundleIsolation(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "project")
	global := filepath.Join(root, "global")
	system := filepath.Join(root, "system")
	vendor := filepath.Join(project, ".okf", "vendor", "outside")
	for _, dir := range []string{project, global, system, vendor} {
		if err := InitBundle(dir); err != nil {
			t.Fatal(err)
		}
		c := &Concept{ID: "facts/shared", Path: "facts/shared.md", Type: "Fact", Title: filepath.Base(dir), Description: "隔离检索标记", Status: "stable"}
		if err := SaveConcept(dir, c, SaveOptions{IsNew: true, AutoIndex: true, AutoLog: true, Actor: "agent/test"}); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("OKF_USER_DIR", global)
	t.Setenv("OKF_SYSTEM_DIR", system)
	call := func(bundle, name string, args map[string]any) map[string]any {
		t.Helper()
		request, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": name, "arguments": args}})
		if err != nil {
			t.Fatal(err)
		}
		responses := runMCPConversation(t, bundle, []string{string(request)})
		if len(responses) != 1 {
			t.Fatalf("响应数 = %d", len(responses))
		}
		result, ok := responses[0].Result.(map[string]any)
		if !ok {
			t.Fatalf("无效响应: %+v", responses[0])
		}
		return result
	}
	for _, bundle := range []string{project, global} {
		t.Run(filepath.Base(bundle), func(t *testing.T) {
			t.Setenv("OKF_MCP_ROOT", bundle)
			for _, scope := range []string{"", "project"} {
				result := call(bundle, "okf_search", map[string]any{"query": "隔离检索", "scope": scope})
				if result["isError"] == true {
					t.Fatalf("本库检索失败: %+v", result)
				}
				data := result["structuredContent"].(map[string]any)
				items := data["results"].([]any)
				if len(items) != 1 || items[0].(map[string]any)["title"] != filepath.Base(bundle) {
					t.Fatalf("发生跨库混入: %+v", data)
				}
			}
			for _, scope := range []string{"all", "bundle", "user", "system", "vendor", " ALL "} {
				if result := call(bundle, "okf_search", map[string]any{"query": "隔离检索", "scope": scope}); result["isError"] != true {
					t.Fatalf("跨层或已移除 scope %q 未被拒绝: %+v", scope, result)
				}
			}
			for _, id := range []string{"user:facts/shared", "system:facts/shared", "@outside/facts/shared", "okf://user/facts/shared", "okf://system/facts/shared", "okf://@outside/facts/shared", "../global/facts/shared", filepath.Join(global, "facts", "shared.md")} {
				if result := call(bundle, "okf_show", map[string]any{"concept_id": id}); result["isError"] != true {
					t.Fatalf("跨层引用 %q 未被拒绝: %+v", id, result)
				}
			}
			for _, id := range []string{"facts/shared", "facts/shared.md"} {
				result := call(bundle, "okf_show", map[string]any{"concept_id": id})
				sc, ok := result["structuredContent"].(map[string]any)
				if result["isError"] == true || !ok || sc["title"] != filepath.Base(bundle) || sc["scope"] != "project" {
					t.Fatalf("本库读取失败或缺少 scope 字段: %+v", result)
				}
			}
			// 传入相对别名 "." 或与绑定目录同名的 bundle 不应拼接成双层目录报错。
			for _, relAlias := range []string{".", filepath.Base(bundle), "./" + filepath.Base(bundle)} {
				result := call(bundle, "okf_search", map[string]any{"query": "隔离检索", "bundle": relAlias})
				if result["isError"] == true {
					t.Fatalf("相对本库别名 %q 报错: %+v", relAlias, result)
				}
			}
			// okf_changes 在绑定模式下可查询本库，且拒绝外部 bundle。
			if ch := call(bundle, "okf_changes", map[string]any{"since": "1d"}); ch["isError"] == true {
				t.Fatalf("本库 okf_changes 失败: %+v", ch)
			}
			outside := global
			if bundle == global {
				outside = project
			}
			for _, tool := range []string{"okf_search", "okf_show", "okf_create", "okf_update", "okf_relate", "okf_validate", "okf_changes"} {
				result := call(bundle, tool, map[string]any{"bundle": outside, "query": "隔离检索", "concept_id": "facts/shared", "type": "Fact", "title": "不应写入", "since": "1d"})
				if result["isError"] != true {
					t.Fatalf("%s 越界未被拒绝: %+v", tool, result)
				}
			}
		})
	}
	for _, dir := range []string{project, global, system, vendor} {
		b, err := LoadBundle(dir)
		if err != nil || b.Concepts["facts/shared"].Title != filepath.Base(dir) {
			t.Fatalf("越界请求修改了 %s: %v", dir, err)
		}
	}
	// 缺少项目库时，即使全局库包含同名数据，也不能静默返回全局结果。
	missing := filepath.Join(root, "missing")
	t.Setenv("OKF_MCP_ROOT", missing)
	for _, tool := range []string{"okf_search", "okf_show"} {
		result := call(missing, tool, map[string]any{"query": "隔离检索", "concept_id": "user:facts/shared"})
		if result["isError"] != true {
			t.Fatalf("缺库时静默回退: %+v", result)
		}
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatalf("缺库查询创建了目录: %v", err)
	}
}

func TestChineseSearchWithV061Scoring(t *testing.T) {
	b := &Bundle{Concepts: map[string]*Concept{
		"facts/auth":  {ID: "facts/auth", Type: "Fact", Title: "登录鉴权", Description: "用户登录权限校验与 API token", Tags: []string{"中文检索", "鉴权"}},
		"facts/ui":    {ID: "facts/ui", Type: "Fact", Title: "UI 布局", Description: "界面排版"},
		"facts/other": {ID: "facts/other", Type: "Fact", Title: "Decision required", Description: "无关概念"},
	}}
	for query, want := range map[string]string{"登录": "facts/auth", "鉴权": "facts/auth", "API token": "facts/auth", "UI": "facts/ui"} {
		results, err := b.SearchAdvanced(SearchOptions{Query: query, Limit: 10})
		if err != nil || len(results) == 0 || results[0].ConceptID != want {
			t.Fatalf("查询 %q 召回失败: %+v, %v", query, results, err)
		}
		if strings.EqualFold(query, "UI") && len(results) != 1 {
			t.Fatalf("短词产生误匹配: %+v", results)
		}
	}
	results, err := b.SearchAdvanced(SearchOptions{Query: "鉴权", Filter: "tags=中文检索"})
	if err != nil || len(results) != 1 {
		t.Fatalf("中文标签过滤失败: %+v, %v", results, err)
	}
}

func TestMCPUpdatePreservesRelatedConceptsAndWarnsOversizedProgress(t *testing.T) {
	bundle := filepath.Join(t.TempDir(), "knowledge")
	if err := InitBundle(bundle); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OKF_MCP_ROOT", bundle)

	call := func(name string, args map[string]any) map[string]any {
		t.Helper()
		req, err := json.Marshal(map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"method":  "tools/call",
			"params":  map[string]any{"name": name, "arguments": args},
		})
		if err != nil {
			t.Fatal(err)
		}
		resps := runMCPConversation(t, bundle, []string{string(req)})
		if len(resps) != 1 {
			t.Fatalf("响应数 = %d", len(resps))
		}
		return resps[0].Result.(map[string]any)
	}

	if r := call("okf_create", map[string]any{
		"concept_id":  "facts/a",
		"type":        "Fact",
		"title":       "概念 A",
		"description": "主概念",
		"body":        "# 主体\n初版内容",
	}); r["isError"] == true {
		t.Fatalf("创建 facts/a 失败: %+v", r)
	}
	if r := call("okf_create", map[string]any{
		"concept_id":  "facts/b",
		"type":        "Fact",
		"title":       "概念 B",
		"description": "关联概念",
	}); r["isError"] == true {
		t.Fatalf("创建 facts/b 失败: %+v", r)
	}
	if r := call("okf_relate", map[string]any{
		"source_id":   "facts/a",
		"target_id":   "facts/b",
		"description": "依赖关系",
	}); r["isError"] == true {
		t.Fatalf("关联失败: %+v", r)
	}

	// 更新 body 且未显式携带 Related Concepts 时，应自动保留原有关联。
	if r := call("okf_update", map[string]any{
		"concept_id": "facts/a",
		"body":       "# 主体\n第二版正文",
	}); r["isError"] == true {
		t.Fatalf("更新 body 失败: %+v", r)
	}
	shown := call("okf_show", map[string]any{"concept_id": "facts/a"})
	bodyStr := shown["structuredContent"].(map[string]any)["body"].(string)
	if !strings.Contains(bodyStr, "第二版正文") || !strings.Contains(bodyStr, "b.md") {
		t.Fatalf("更新正文丢失了 Related Concepts 关联: %q", bodyStr)
	}

	// 显式传入新的 Related Concepts 时，应尊重调用方覆盖。
	if r := call("okf_update", map[string]any{
		"concept_id": "facts/a",
		"body":       "# 主体\n第三版正文\n\n# Related Concepts\n",
	}); r["isError"] == true {
		t.Fatalf("显式覆写 Related 失败: %+v", r)
	}
	shown2 := call("okf_show", map[string]any{"concept_id": "facts/a"})
	if strings.Contains(shown2["structuredContent"].(map[string]any)["body"].(string), "b.md") {
		t.Fatalf("显式覆写 Related Concepts 时不应强行拼回旧链接")
	}

	// progress/current 超长时：okf_update 和 okf_show 均发出非致命 warning，且 max_lines 可按需截断。
	longLines := make([]string, 0, 100)
	for i := 1; i <= 100; i++ {
		longLines = append(longLines, "## 记录行 "+strings.Repeat("进展摘要", 4))
	}
	longBody := strings.Join(longLines, "\n")
	if r := call("okf_create", map[string]any{
		"concept_id":  "progress/current",
		"type":        "Progress",
		"title":       "当前进度",
		"description": "项目进度看板",
		"body":        "# 当前进度\n短内容",
	}); r["isError"] == true {
		t.Fatalf("创建 progress/current 失败: %+v", r)
	}
	upd := call("okf_update", map[string]any{
		"concept_id": "progress/current",
		"body":       longBody,
	})
	if upd["isError"] == true {
		t.Fatalf("更新长 progress/current 失败: %+v", upd)
	}
	updSC := upd["structuredContent"].(map[string]any)
	if w, _ := updSC["warning"].(string); !strings.Contains(w, "progress/archive-YYYY-MM") {
		t.Fatalf("超长 progress/current 未触发归档建议 warning: %+v", updSC)
	}

	truncShow := call("okf_show", map[string]any{
		"concept_id": "progress/current",
		"max_lines":  10,
	})
	if truncShow["isError"] == true {
		t.Fatalf("okf_show(max_lines) 失败: %+v", truncShow)
	}
	truncSC := truncShow["structuredContent"].(map[string]any)
	if truncSC["truncated"] != true {
		t.Fatalf("期望 truncated=true，得到: %+v", truncSC)
	}
	if w, _ := truncSC["warning"].(string); !strings.Contains(w, "progress/archive-YYYY-MM") {
		t.Fatalf("okf_show 未携带超长 warning: %+v", truncSC)
	}
	if raw, exists := truncSC["raw_content"]; exists && raw != "" {
		t.Fatalf("截断响应不应重复携带完整 raw_content")
	}
}
