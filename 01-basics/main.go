package main

import "fmt"

func analyze(scores []float64, threshold float64) (float64, []float64, error) {
	if len(scores) == 0 {
		return 0.0, nil, fmt.Errorf("scores不可為空")
	}

	total := 0.0
	ngScores := []float64{}

	for _, s := range scores { // 用 for 迴圈把每個分數加進 total，並且檢查每個分數，s >= threshold NG就加 1
		total += s

		if s >= threshold {
			ngScores = append(ngScores, s)
		}
	}

	avg := total / float64(len(scores))

	return avg, ngScores, nil // 3. 回傳 ngScores 和 avg
}

func report(scores []float64, threshold float64) {
	avg, ngScores, err := analyze(scores, threshold)

	if err != nil { // 判斷error是否為nil
		fmt.Println("錯誤:", err)
		return
	}

	fmt.Printf("總分平均: %.2f\n", avg) // 印出total的結果
	fmt.Printf("filterNG 的結果: %.2f\n", ngScores)
}

func main() { // func可能會跟Python的def類似
	scores := []float64{0.12, 0.85, 0.33} // 這裡是在定義scores作為float64的變數

	report(scores, 0.5)

	scores2 := []float64{0.12, 0.85, 0.33, 0.91, 0.47}
	report(scores2, 0.5)
}
