package main

import (
	"errors"
	"fmt"
	"html"
	"io/fs"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

var (
	shareRoot      string
	errForbidden   = errors.New("access denied")
	errSearchLimit = errors.New("search limit reached")
)

const searchResultLimit = 200

type searchHit struct {
	Name     string
	FullPath string
	RelPath  string
	IsDir    bool
}

func main() {
	port := portFromExeName()
	shareRoot, _ = filepath.Abs(".")
	if len(os.Args) > 1 {
		shareRoot, _ = filepath.Abs(os.Args[1])
	}
	shareRoot = filepath.Clean(shareRoot)

	fmt.Printf("Monitor Port:%d\n", port)
	printLocalIPs(port)
	fmt.Printf("Share: %s\n", shareRoot)

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/", homeHandler)
	r.GET("/index.html", homeHandler)
	r.GET("/Directory/*path", directoryHandler)
	r.GET("/File/*path", fileHandler)
	r.GET("/search", searchHandler)
	r.GET("/favicon.ico", faviconHandler)

	addr := fmt.Sprintf("0.0.0.0:%d", port)
	if err := r.Run(addr); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}

func portFromExeName() int {
	port := 8080
	exe, err := os.Executable()
	if err == nil {
		re := regexp.MustCompile(`(?i)\[(.*)\]`)
		match := re.FindStringSubmatch(filepath.Base(exe))
		if len(match) >= 2 {
			if p, err := strconv.Atoi(match[1]); err == nil && p > 0 {
				return p
			}
		}
	}
	if p := os.Getenv("SHARDIR_PORT"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			return v
		}
	}
	return port
}

func printLocalIPs(port int) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return
	}
	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok || ipNet.IP.IsLoopback() {
			continue
		}
		ip := ipNet.IP.To4()
		if ip == nil {
			continue
		}
		fmt.Println(formatAccessURL(ip.String(), port))
	}
}

func formatAccessURL(ip string, port int) string {
	if port == 80 {
		return fmt.Sprintf("http://%s/", ip)
	}
	return fmt.Sprintf("http://%s:%d/", ip, port)
}

func encodePathForURL(path string) string {
	return url.PathEscape(filepath.ToSlash(path))
}

func pathFromRequest(raw string) string {
	decoded, err := url.PathUnescape(raw)
	if err != nil {
		return raw
	}
	return filepath.FromSlash(decoded)
}

func isWithinShareRoot(path string) bool {
	rel, err := filepath.Rel(shareRoot, path)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func resolveSharedPath(requested string) (string, error) {
	path, err := filepath.Abs(requested)
	if err != nil {
		return "", err
	}
	path = filepath.Clean(path)
	if !isWithinShareRoot(path) {
		return "", errForbidden
	}
	return path, nil
}

func homeHandler(c *gin.Context) {
	renderDirectory(c, shareRoot)
}

func directoryHandler(c *gin.Context) {
	raw := strings.TrimPrefix(c.Param("path"), "/")
	renderDirectory(c, pathFromRequest(raw))
}

func fileHandler(c *gin.Context) {
	raw := strings.TrimPrefix(c.Param("path"), "/")
	path, err := resolveSharedPath(pathFromRequest(raw))
	if err != nil {
		if errors.Is(err, errForbidden) {
			c.String(403, "access denied")
			return
		}
		c.String(400, "invalid path")
		return
	}

	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		c.String(404, "file not found")
		return
	}

	c.FileAttachment(path, filepath.Base(path))
}

func faviconHandler(c *gin.Context) {
	c.Data(200, "image/x-icon", faviconData)
}

func searchHandler(c *gin.Context) {
	query := strings.TrimSpace(c.Query("q"))
	if query == "" {
		c.Redirect(302, "/")
		return
	}

	hits, truncated := searchFiles(query, searchResultLimit)
	renderSearchResults(c, query, hits, truncated)
}

func searchFiles(query string, limit int) ([]searchHit, bool) {
	needle := strings.ToLower(query)
	hits := make([]searchHit, 0, min(limit, 32))
	truncated := false

	_ = filepath.WalkDir(shareRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !isWithinShareRoot(path) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.Contains(strings.ToLower(d.Name()), needle) {
			return nil
		}

		rel, err := filepath.Rel(shareRoot, path)
		if err != nil {
			rel = d.Name()
		}
		hits = append(hits, searchHit{
			Name:     d.Name(),
			FullPath: path,
			RelPath:  rel,
			IsDir:    d.IsDir(),
		})
		if len(hits) >= limit {
			truncated = true
			return errSearchLimit
		}
		return nil
	})

	return hits, truncated
}

func renderSearchResults(c *gin.Context, query string, hits []searchHit, truncated bool) {
	var b strings.Builder
	b.WriteString(`<a style="color: #000000" href="/">/</a><br>`)
	b.WriteString(fmt.Sprintf(`<p style="margin: 12px 0; color: #666;">找到 %d 个结果`, len(hits)))
	if truncated {
		b.WriteString(fmt.Sprintf("（仅显示前 %d 个", searchResultLimit))
	}
	b.WriteString(`）</p>`)

	if len(hits) == 0 {
		b.WriteString(`<p>没有匹配的文件或文件夹。</p>`)
	} else {
		for _, hit := range hits {
			label := hit.RelPath
			if hit.IsDir {
				b.WriteString(fmt.Sprintf(
					`<a style="color: #00aaaa" href="/Directory/%s">%s</a><br>`,
					encodePathForURL(hit.FullPath),
					html.EscapeString(label),
				))
				continue
			}
			b.WriteString(fmt.Sprintf(
				`<a style="color: #FF00ff" href="/File/%s">%s</a><br>`,
				encodePathForURL(hit.FullPath),
				html.EscapeString(label),
			))
		}
	}

	subtitle := fmt.Sprintf(`Search: "%s"`, query)
	renderHTML(c, renderPageHTML(subtitle, b.String(), query))
}

func renderDirectory(c *gin.Context, dir string) {
	path, err := resolveSharedPath(dir)
	if err != nil {
		if errors.Is(err, errForbidden) {
			c.String(403, "access denied")
			return
		}
		c.String(400, "invalid path")
		return
	}

	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		c.String(404, "directory not found")
		return
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		c.String(500, "read directory failed")
		return
	}

	var b strings.Builder
	b.WriteString(`<a style="color: #000000" href="/">/</a><br>`)
	if path != shareRoot {
		parent := filepath.Dir(path)
		b.WriteString(fmt.Sprintf(`<a style="color: #000000" href="/Directory/%s">../</a><br>`, encodePathForURL(parent)))
	}

	for _, entry := range entries {
		full := filepath.Join(path, entry.Name())
		if entry.IsDir() {
			b.WriteString(fmt.Sprintf(
				`<a style="color: #00aaaa" href="/Directory/%s">%s</a><br>`,
				encodePathForURL(full),
				html.EscapeString(entry.Name()),
			))
			continue
		}
		b.WriteString(fmt.Sprintf(
			`<a style="color: #FF00ff" href="/File/%s">%s</a><br>`,
			encodePathForURL(full),
			html.EscapeString(entry.Name()),
		))
	}

	renderHTML(c, renderPageHTML(path, b.String(), ""))
}

func renderHTML(c *gin.Context, page string) {
	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Data(200, "text/html; charset=UTF-8", []byte(page))
}

func renderPageHTML(currentPath, listing, searchQuery string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
<meta charset="UTF-8">
<link rel="icon" href="/favicon.ico" type="image/x-icon">
<title>Share Directory</title>
<style>
body { font-family: Segoe UI, sans-serif; margin: 0; color: #222; background: #fafafa; }
.topbar { background: #fff; border-bottom: 1px solid #ddd; padding: 16px 24px; }
.header { display: flex; align-items: center; gap: 12px; margin-bottom: 14px; }
.header img { width: 40px; height: 40px; }
.header-main { flex: 1; min-width: 0; }
.header h1 { margin: 0; font-size: 20px; font-weight: 600; }
.path { margin: 4px 0 0; font-size: 13px; color: #666; word-break: break-all; }
.search-bar { display: flex; align-items: center; gap: 10px; padding: 12px 16px; background: #f0f4ff; border: 1px solid #c5d4f5; border-radius: 8px; }
.search-bar label { font-size: 14px; font-weight: 600; color: #334; white-space: nowrap; }
.search-bar input { flex: 1; min-width: 0; padding: 8px 12px; border: 1px solid #aab; border-radius: 6px; font-size: 15px; background: #fff; }
.search-bar button { padding: 8px 18px; border: none; border-radius: 6px; background: #4a7cff; color: #fff; font-size: 14px; font-weight: 600; cursor: pointer; }
.search-bar button:hover { background: #3568eb; }
.content { padding: 20px 24px; }
.listing a { text-decoration: none; line-height: 1.8; }
.listing a:hover { text-decoration: underline; }
</style>
</head>
<body>
<div class="topbar">
<div class="header">
<img src="/favicon.ico" alt="Shardir">
<div class="header-main">
<h1>Share Directory</h1>
<p class="path">%s</p>
</div>
</div>
<form class="search-bar" action="/search" method="get">
<label for="q">搜索</label>
<input id="q" type="search" name="q" value="%s" placeholder="输入文件名关键词...">
<button type="submit">搜索</button>
</form>
</div>
<div class="content">
<div class="listing">%s</div>
</div>
</body>
</html>`, html.EscapeString(currentPath), html.EscapeString(searchQuery), listing)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
