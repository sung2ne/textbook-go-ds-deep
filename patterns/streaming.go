package patterns

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// 나쁜 예 — 전체를 메모리에 올림
func processAllAtOnce(r io.Reader) ([]string, error) {
	data, err := io.ReadAll(r) // 전체 읽기
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(data), "\n") // 전체 분할
	return lines, nil
}

// 좋은 예 — 줄 단위 스트리밍
func processStreaming(r io.Reader, process func(string) error) error {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		if err := process(scanner.Text()); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func example() {
	data := strings.NewReader("line1\nline2\nline3\n")
	_ = processStreaming(data, func(line string) error {
		fmt.Println(line)
		return nil
	})
}