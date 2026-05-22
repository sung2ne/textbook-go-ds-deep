package etcd_patterns

import (
	"encoding/json"
	"fmt"
	"go.etcd.io/bbolt"
)

// BoltDBDemo는 BoltDB(bbolt) 사용 예제입니다.
func BoltDBDemo() error {
	
	db, err := bbolt.Open("/tmp/demo.db", 0600, nil)
	if err != nil {
		return err
	}
	defer db.Close()

	// 쓰기 트랜잭션
	err = db.Update(func(tx *bbolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists([]byte("pods"))
		if err != nil {
			return err
		}
		data, _ := json.Marshal(map[string]string{
			"name":      "my-pod",
			"namespace": "default",
			"status":    "Running",
		})
		return b.Put([]byte("default/my-pod"), data)
	})
	if err != nil {
		return err
	}

	// 읽기 트랜잭션
	return db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("pods"))
		v := b.Get([]byte("default/my-pod"))
		fmt.Printf("Pod 데이터: %s\n", v)

		// 범위 순회: "default/" prefix로 시작하는 모든 키
		c := b.Cursor()
		prefix := []byte("default/")
		for k, v := c.Seek(prefix); k != nil && hasPrefix(k, prefix); k, v = c.Next() {
			fmt.Printf("  %s: %s\n", k, v)
		}
		return nil
	})
	
}

func hasPrefix(k, prefix []byte) bool {
	if len(k) < len(prefix) {
		return false
	}
	for i, b := range prefix {
		if k[i] != b {
			return false
		}
	}
	return true
}