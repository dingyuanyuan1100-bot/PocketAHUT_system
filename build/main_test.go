package main

import "testing"

// TestIsRaceBuildFailure 验证 -race 失败类型判定：
// 仅构建失败（[build failed]）应降级；测试失败 / data race 检测失败必须上抛、不降级。
func TestIsRaceBuildFailure(t *testing.T) {
	cases := []struct {
		name   string
		stderr string
		want   bool
	}{
		{"build_failed", "FAIL\tgithub.com/domye/campus/pkg/x [build failed]", true},
		{"gcc_missing", "exec: \"gcc\": executable file not found in %PATH%\nFAIL [build failed]", true},
		{"data_race", "WARNING: DATA RACE\n==================\nFAIL\tgithub.com/domye/campus/internal/x\t0.5s", false},
		{"test_failed", "--- FAIL: TestFoo (0.00s)\nFAIL\tgithub.com/domye/campus/internal/x\t0.5s", false},
		{"clean", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := isRaceBuildFailure(c.stderr); got != c.want {
				t.Errorf("isRaceBuildFailure(%q) = %v, want %v", c.stderr, got, c.want)
			}
		})
	}
}
