package ai

import (
	"context"
	"fmt"

	"online-judge-lite/internal/model"
)

type ExplanationRequest struct {
	Problem    *model.Problem
	Submission model.Submission
	Cases      []model.SubmissionCaseResult
}

type Explanation struct {
	Summary     string   `json:"summary"`
	LikelyCause string   `json:"likely_cause"`
	Evidence    []string `json:"evidence"`
	Suggestions []string `json:"suggestions"`
}

type Provider interface {
	Explain(ctx context.Context, request ExplanationRequest) (Explanation, error)
}

type MockProvider struct{}

func (MockProvider) Explain(_ context.Context, request ExplanationRequest) (Explanation, error) {
	switch request.Submission.Verdict {
	case model.VerdictCE:
		return Explanation{
			Summary:     "这次提交没有通过编译，属于编译错误。",
			LikelyCause: "语法错误、头文件缺失、类型不匹配或本地编译环境与题目语言配置不一致。",
			Evidence:    firstNonEmpty("编译器输出: "+truncate(request.Submission.CompileOutput, 240), "编译器没有返回详细输出。"),
			Suggestions: []string{
				"先在本地使用 C++17 标准编译，确认没有语法错误。",
				"检查分号、括号匹配、头文件和变量作用域。",
				"如果使用非标准扩展，改为标准库实现。",
			},
		}, nil
	case model.VerdictWA:
		return Explanation{
			Summary:     "这次提交运行完成，但输出与标准答案不一致，属于答案错误。",
			LikelyCause: "边界条件、输入解析、整数溢出或算法逻辑与题意不完全一致。",
			Evidence:    failingCaseEvidence(request.Cases),
			Suggestions: []string{
				"先用样例和最小反例手算一遍，确认状态转移或分支条件。",
				"检查输出格式，特别是空格、换行和多组数据处理。",
				"关注 0、1、最大值、重复元素等边界输入。",
			},
		}, nil
	case model.VerdictTLE:
		return Explanation{
			Summary:     "这次提交超过题目时间限制，属于运行超时。",
			LikelyCause: "算法复杂度过高、死循环、递归没有收敛或 I/O 处理效率不足。",
			Evidence:    failingCaseEvidence(request.Cases),
			Suggestions: []string{
				"根据数据范围重新估算复杂度，优先考虑 O(n log n) 或更低的做法。",
				"检查循环边界和递归终止条件。",
				"使用 fast I/O，并避免在大循环中频繁刷新输出。",
			},
		}, nil
	case model.VerdictRE, model.VerdictMLE:
		return Explanation{
			Summary:     "这次提交在运行阶段异常结束。",
			LikelyCause: "数组越界、空指针、除零、递归栈过深或内存使用超过限制。",
			Evidence:    failingCaseEvidence(request.Cases),
			Suggestions: []string{
				"检查所有数组下标和容器访问是否越界。",
				"确认递归深度和动态分配内存不会超过限制。",
				"对除法、取模、指针和迭代器访问增加边界判断。",
			},
		}, nil
	default:
		return Explanation{
			Summary:     "当前提交状态不需要失败解释。",
			LikelyCause: "提交尚未失败或已经通过。",
			Evidence:    []string{fmt.Sprintf("当前 verdict: %s", request.Submission.Verdict)},
			Suggestions: []string{"等待评测完成，或查看具体测试点结果。"},
		}, nil
	}
}

func failingCaseEvidence(cases []model.SubmissionCaseResult) []string {
	for _, c := range cases {
		if c.Verdict != model.VerdictAC {
			return []string{
				fmt.Sprintf("首个失败测试点 #%d: verdict=%s, stdout=%q, stderr=%q", c.CaseIndex, c.Verdict, truncate(c.Stdout, 120), truncate(c.Stderr, 120)),
			}
		}
	}
	return []string{"没有记录到失败测试点详情。"}
}

func firstNonEmpty(values ...string) []string {
	for _, value := range values {
		if value != "" {
			return []string{value}
		}
	}
	return nil
}

func truncate(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return value[:limit] + "..."
}
