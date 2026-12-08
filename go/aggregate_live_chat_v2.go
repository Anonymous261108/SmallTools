package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// ユーザーごとの統計を保持する構造体
type Stats struct {
	Comments  int
	Superchat int
}

// ソート用の構造体
type UserStat struct {
	User  string
	Stats Stats
}

func main() {
	// コマンドライン引数のチェック
	if len(os.Args) < 2 {
		fmt.Println("使い方: go run main.go <チャットデータのファイル名>")
		fmt.Println("例: go run main.go chat.txt")
		os.Exit(1)
	}

	inputFilename := os.Args[1]
	// 拡張子を除いたファイル名に _result.txt を付与
	outputFilename := strings.TrimSuffix(inputFilename, ".txt") + "_result.txt"

	userStats := make(map[string]*Stats)

	// 正規表現のコンパイル
	reSC := regexp.MustCompile(`【スパチャ\s*\(¥([\d,]+)\)】\s*@([^\s:]+)`)
	reSticker := regexp.MustCompile(`【スーパーステッカー\s*\(¥([\d,]+)\)】\s*@([^\s:]+)`)
	reMember := regexp.MustCompile(`【メンバー継続[^】]*】\s*@([^:]+):\s*(.*)`)
	reComment := regexp.MustCompile(`\[.*?\]\s*@([^:]+):\s*(.*)`)

	// ファイル読み込み
	file, err := os.Open(inputFilename)
	if err != nil {
		fmt.Printf("エラー: 入力ファイル '%s' が見つかりません。\n", inputFilename)
		os.Exit(1)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var user string
		var amount int
		matched := false

		// スパチャの判定
		if matches := reSC.FindStringSubmatch(line); matches != nil {
			amount = parseAmount(matches[1])
			user = strings.TrimSpace(matches[2])
			matched = true
		} else if matches := reSticker.FindStringSubmatch(line); matches != nil {
			// スーパーステッカーの判定
			amount = parseAmount(matches[1])
			user = strings.TrimSpace(matches[2])
			matched = true
		} else if matches := reMember.FindStringSubmatch(line); matches != nil {
			// メンバー継続の判定
			user = strings.TrimSpace(matches[1])
			matched = true
		} else if matches := reComment.FindStringSubmatch(line); matches != nil {
			// 通常コメントの判定
			user = strings.TrimSpace(matches[1])
			matched = true
		}

		if matched {
			if _, ok := userStats[user]; !ok {
				userStats[user] = &Stats{}
			}
			userStats[user].Comments++
			userStats[user].Superchat += amount
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("エラー: ファイルの読み込み中に問題が発生しました: %v\n", err)
		os.Exit(1)
	}

	// ソート用にスライスに変換
	var sortedUsers []UserStat
	for u, s := range userStats {
		sortedUsers = append(sortedUsers, UserStat{u, *s})
	}

	// ソート: スパチャ額(降順) -> 書き込み回数(降順)
	sort.Slice(sortedUsers, func(i, j int) bool {
		if sortedUsers[i].Stats.Superchat != sortedUsers[j].Stats.Superchat {
			return sortedUsers[i].Stats.Superchat > sortedUsers[j].Stats.Superchat
		}
		return sortedUsers[i].Stats.Comments > sortedUsers[j].Stats.Comments
	})

	// 出力テキストの作成
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%-16s | %-10s | %-10s\n", "ユーザー名", "書き込み回数", "スパチャ合計"))
	sb.WriteString(strings.Repeat("-", 46) + "\n")

	for _, us := range sortedUsers {
		// 金額のカンマ区切り形式は fmt で直接できないため、簡易的に実装
		formattedAmount := formatComma(us.Stats.Superchat)
		sb.WriteString(fmt.Sprintf("@%-15s | %6d回      | ¥%7s\n", us.User, us.Stats.Comments, formattedAmount))
	}

	resultText := sb.String()

	// ファイル書き出し
	err = os.WriteFile(outputFilename, []byte(resultText), 0644)
	if err != nil {
		fmt.Printf("エラー: ファイルの書き込みに失敗しました: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("集計が完了しました。結果を '%s' に保存しました。\n", outputFilename)
	fmt.Printf("\n--- 集計結果プレビュー ---\n%s", resultText)
}

// カンマ付き文字列を数値に変換する補助関数
func parseAmount(s string) int {
	s = strings.ReplaceAll(s, ",", "")
	val, _ := strconv.Atoi(s)
	return val
}

// 数値をカンマ区切り文字列に変換する補助関数
func formatComma(n int) string {
	s := strconv.Itoa(n)
	if len(s) <= 3 {
		return s
	}
	var res []string
	for len(s) > 3 {
		res = append([]string{s[len(s)-3:]}, res...)
		s = s[:len(s)-3]
	}
	res = append([]string{s}, res...)
	return strings.Join(res, ",")
}
