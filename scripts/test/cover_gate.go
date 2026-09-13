// cover_gate 解析 go test -coverprofile 产物，执行覆盖率门禁。
//
// 用法：go run ./scripts/test/cover_gate.go cover.out
// 退出码非 0 表示门禁失败。规则：
//   - 全量平均语句覆盖率 < 50% 失败；
//   - P0 四包（jwxt/vpncas/user/client application 层）各 < 60% 失败。
//
// 解析直接读 cover.out 文本（首行 mode，其后每行一个语句块），
// 不依赖 go tool cover 子进程，保证离线可跑且可独立作为 CI 步骤。
package main

import (
	"bufio"
	"fmt"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
)

const (
	// totalGate 全量平均覆盖率门槛（%），低于则门禁失败。
	totalGate = 50.0
	// p0Gate P0 核心包覆盖率门槛（%），低于则门禁失败。
	p0Gate = 60.0
)

// p0Packages 需要单独守门的 P0 核心包（核心业务编排层）。
var p0Packages = []string{
	"github.com/domye/campus/internal/jwxt/application",
	"github.com/domye/campus/internal/vpncas/application",
	"github.com/domye/campus/internal/client",
	"github.com/domye/campus/internal/user/application",
}

// pkgStat 单个包的语句覆盖统计。
type pkgStat struct {
	total   int
	covered int
}

// coverage 返回该包语句覆盖率百分比。
func (s *pkgStat) coverage() float64 {
	return pct(s.covered, s.total)
}

// parseCover 解析 cover.out，返回按包聚合的统计与全量语句数/已覆盖数。
// 仅主流程单线程调用，不支持并发。
func parseCover(file string) (map[string]*pkgStat, int, int) {
	f, err := os.Open(file)
	if err != nil {
		fatalf("打开覆盖率文件失败: %v", err)
	}
	defer f.Close()

	stats := make(map[string]*pkgStat)
	var total, covered int
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		pkg, num, count, ok := parseCoverLine(scanner.Text())
		if !ok {
			continue
		}
		st := stats[pkg]
		if st == nil {
			st = &pkgStat{}
			stats[pkg] = st
		}
		st.total += num
		total += num
		if count > 0 {
			st.covered += num
			covered += num
		}
	}
	return stats, total, covered
}

// parseCoverLine 解析单行 cover profile（<文件>:<位置> <语句数> <命中数>）。
// 空行、mode 头与畸形行返回 ok=false。
func parseCoverLine(rawLine string) (pkg string, num, count int, ok bool) {
	line := strings.TrimSpace(rawLine)
	if line == "" || strings.HasPrefix(line, "mode:") {
		return "", 0, 0, false
	}
	fields := strings.Fields(line)
	if len(fields) < 3 {
		return "", 0, 0, false
	}
	num, err1 := strconv.Atoi(fields[1])
	count, err2 := strconv.Atoi(fields[2])
	if err1 != nil || err2 != nil {
		return "", 0, 0, false
	}
	idx := strings.LastIndex(fields[0], ":")
	if idx <= 0 {
		// 畸形行（无位置分隔符）跳过，避免切片越界
		return "", 0, 0, false
	}
	return path.Dir(fields[0][:idx]), num, count, true
}

// main 计算并报告覆盖率，不达标则以非 0 退出。
func main() {
	if len(os.Args) != 2 {
		fatalf("用法: cover_gate <cover.out>")
	}
	stats, total, covered := parseCover(os.Args[1])
	if total == 0 {
		fatalf("cover.out 无有效语句块，无法评估覆盖率，门禁失败")
	}

	totalCov := pct(covered, total)
	pass := totalCov >= totalGate
	printLine("全量平均覆盖率", totalCov, totalGate, pass)
	allPass := pass

	// P0 四包门禁；无数据的包按 0% 计，必然失败，避免漏报。
	for _, pkg := range p0Packages {
		cov := 0.0
		if st := stats[pkg]; st != nil {
			cov = st.coverage()
		}
		pass := cov >= p0Gate
		printLine(pkg, cov, p0Gate, pass)
		allPass = allPass && pass
	}

	printOthers(stats)

	fmt.Printf("\n门禁结果: ")
	if allPass {
		fmt.Println("通过")
		return
	}
	fmt.Println("失败（覆盖率未达门槛）")
	os.Exit(1)
}

// printLine 输出一行覆盖率报告并标注是否达到门槛。
func printLine(name string, cov, gate float64, pass bool) {
	status := "OK"
	if !pass {
		status = "FAIL"
	}
	fmt.Printf("  %-72s %6.1f%% (≥%.0f%%)  %s\n", name, cov, gate, status)
}

// printOthers 输出不参与门禁的其余各包覆盖率明细。
func printOthers(stats map[string]*pkgStat) {
	isP0 := make(map[string]bool, len(p0Packages))
	for _, p := range p0Packages {
		isP0[p] = true
	}
	names := make([]string, 0, len(stats))
	for p := range stats {
		if !isP0[p] {
			names = append(names, p)
		}
	}
	sort.Strings(names)
	for _, p := range names {
		fmt.Printf("  %-72s %6.1f%%\n", p, stats[p].coverage())
	}
}

// pct 计算语句覆盖率百分比。
func pct(covered, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(covered) / float64(total) * 100
}

// fatalf 输出错误并终止进程。
func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
