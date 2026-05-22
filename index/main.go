package main

import "fmt"

type User struct {
	ID    int
	Email string
	Tags  []string
}

type UserIndex struct {
	byID    map[int]*User
	byEmail map[string]*User
	byTag   map[string][]*User
}

func buildIndex(users []*User) *UserIndex {
	idx := &UserIndex{
		byID:    make(map[int]*User, len(users)),
		byEmail: make(map[string]*User, len(users)),
		byTag:   make(map[string][]*User),
	}
	for _, u := range users {
		idx.byID[u.ID] = u
		idx.byEmail[u.Email] = u
		for _, tag := range u.Tags {
			idx.byTag[tag] = append(idx.byTag[tag], u)
		}
	}
	return idx
}

func main() {
	users := []*User{
		{1, "alice@example.com", []string{"admin", "writer"}},
		{2, "bob@example.com", []string{"writer", "reader"}},
		{3, "carol@example.com", []string{"admin"}},
	}

	idx := buildIndex(users)

	// O(1) ID 조회
	fmt.Println(idx.byID[1].Email) // alice@example.com

	// O(1) 이메일 조회
	fmt.Println(idx.byEmail["bob@example.com"].ID) // 2

	// 태그로 조회
	admins := idx.byTag["admin"]
	for _, u := range admins {
		fmt.Println(u.Email)
	}
}