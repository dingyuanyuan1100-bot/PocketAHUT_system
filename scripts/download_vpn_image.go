// 临时脚本：下载 VPN 内网图片到本地，验证图片是否正常
// 用法: go run scripts/download_vpn_image.go "https://vpncas.ahut.edu.cn/https/{hash}/__local/...png" "output.png"
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("用法: go run scripts/download_vpn_image.go <图片URL> <输出文件>")
		os.Exit(1)
	}

	imgURL := os.Args[1]
	outFile := os.Args[2]

	// 去掉 ?vpn- 追踪参数
	if idx := strings.Index(imgURL, "?vpn-"); idx > 0 {
		imgURL = imgURL[:idx]
	}

	fmt.Printf("下载: %s\n", imgURL)

	req, _ := http.NewRequest("GET", imgURL, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	// 模拟 VPN referer（从图片 URL 推断上级页面）
	if strings.Contains(imgURL, "/https/") {
		parts := strings.SplitN(imgURL, "/", 7)
		if len(parts) >= 6 {
			ref := strings.Join(parts[:6], "/") + "/"
			req.Header.Set("Referer", ref)
		}
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "请求失败: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	fmt.Printf("状态码: %d, Content-Type: %s, 大小: %d\n", resp.StatusCode, resp.Header.Get("Content-Type"), resp.ContentLength)

	body, _ := io.ReadAll(resp.Body)

	// 检测是否为登录页 HTML
	if len(body) > 0 && body[0] == '<' {
		fmt.Fprintf(os.Stderr, "警告: 响应以 '<' 开头，可能是登录页 HTML，前 200 字节:\n%s\n", string(body[:min(200, len(body))]))
	}

	if err := os.WriteFile(outFile, body, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "写入文件失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("已保存到: %s (%d 字节)\n", outFile, len(body))

	// 检测常见图片魔数
	if len(body) >= 4 {
		switch {
		case body[0] == 0x89 && body[1] == 'P' && body[2] == 'N' && body[3] == 'G':
			fmt.Println("✅ 检测为 PNG 图片")
		case body[0] == 0xFF && body[1] == 0xD8:
			fmt.Println("✅ 检测为 JPEG 图片")
		case body[0] == 'G' && body[1] == 'I' && body[2] == 'F':
			fmt.Println("✅ 检测为 GIF 图片")
		case body[0] == 'R' && body[1] == 'I' && body[2] == 'F' && body[3] == 'F':
			fmt.Println("✅ 检测为 WEBP 图片")
		default:
			fmt.Printf("⚠️ 未知格式，前 16 字节: %x\n", body[:min(16, len(body))])
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
