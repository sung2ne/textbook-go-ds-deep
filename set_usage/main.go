package main

import "fmt"

// 방문한 URL 추적
type Crawler struct {
	visited map[string]struct{}
}

func (c *Crawler) Visit(url string) bool {
	if _, ok := c.visited[url]; ok {
		return false // 이미 방문
	}
	c.visited[url] = struct{}{}
	return true // 새 URL
}

// 권한 확인
func hasAllPermissions(userPerms, requiredPerms []string) bool {
	permSet := make(map[string]struct{}, len(userPerms))
	for _, p := range userPerms {
		permSet[p] = struct{}{}
	}
	for _, p := range requiredPerms {
		if _, ok := permSet[p]; !ok {
			return false
		}
	}
	return true
}

func main() {
	c := &Crawler{visited: make(map[string]struct{})}
	fmt.Println(c.Visit("https://example.com"))  // true
	fmt.Println(c.Visit("https://example.com"))  // false (이미 방문)
	fmt.Println(c.Visit("https://example.org"))  // true

	user := []string{"read", "write"}
	required := []string{"read"}
	fmt.Println(hasAllPermissions(user, required)) // true
}