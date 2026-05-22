package layout

// AoS — 구조체의 배열
type PointAoS struct {
	X, Y, Z float64  // 각 Point가 24바이트
}

// 모든 좌표를 합산하는 경우
func sumAoS(points []PointAoS) float64 {
	total := 0.0
	for _, p := range points {
		total += p.X + p.Y + p.Z
	}
	return total
}