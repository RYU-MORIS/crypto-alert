package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"cloud.google.com/go/storage"
)

func main() {
	fmt.Println("ビットコインの価格を取得中...")

	// 👑 ここにあなたの作ったバケット名を設定します
	bucketName := "crypto-alert-storage-20260526"
	objectName := "high_price.txt"

	ctx := context.Background()
	client, err := storage.NewClient(ctx)
	if err != nil {
		fmt.Println("GCP Storageへの接続に失敗しました:", err)
		return
	}
	defer client.Close()

	// 1. 最新価格を取得
	resp, err := http.Get("https://api.coingecko.com/api/v3/simple/price?ids=bitcoin&vs_currencies=jpy")
	if err != nil {
		fmt.Println("価格の取得に失敗しました:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var data map[string]map[string]float64
	json.Unmarshal(body, &data)
	currentPrice := data["bitcoin"]["jpy"]

	fmt.Printf("現在の価格: %.0f円\n", currentPrice)

	// 2. クラウドのバケットから「過去の最高値」ファイルを読み込む
	var highPrice float64
	var highDate string

	rc, err := client.Bucket(bucketName).Object(objectName).NewReader(ctx)
	if err == nil {
		// ファイルが存在した場合、中身を読み込む
		fileData, _ := io.ReadAll(rc)
		rc.Close()

		parts := strings.Split(strings.TrimSpace(string(fileData)), ",")
		if len(parts) == 2 {
			highPrice, _ = strconv.ParseFloat(parts[0], 64)
			highDate = parts[1]
			fmt.Printf("これまでの最高値（クラウド上）: %.0f円 (記録日: %s)\n", highPrice, highDate)
		}
	}

	// 初回実行時やファイルがない場合の割り当て
	if highPrice == 0 {
		highPrice = currentPrice
		highDate = time.Now().Format("2006-01-02")
		fmt.Println("クラウド上にデータがないため、この価格と今日の日付を基準としてスタートします。")
	}

	// 3. 価格の更新チェック ＆ 20%下落の判定
	if currentPrice > highPrice {
		highPrice = currentPrice
		highDate = time.Now().Format("2006-01-02")
		fmt.Printf("🚀 最高値が更新されました！ 新しい最高値: %.0f円 (日付: %s)\n", highPrice, highDate)
	} else {
		dropLimit := highPrice * 0.8

		if currentPrice <= dropLimit {
			dropPercent := ((highPrice - currentPrice) / highPrice) * 100
			fmt.Printf("⚠️ 最高値から20%%以上の暴落を検知！ (現在 %.1f%% 下落)\n", dropPercent)

			// メール送信の処理
			from := "morist.t1@gmail.com"
			password := "xnyzitbfxvlzpjan"
			to := "morist.t1@gmail.com"

			subject := "Subject: 🚨【大暴落警告】ビットコインが前回高値から20%%以上下落！\r\n"
			bodyMsg := fmt.Sprintf("\r\nビットコインが、%s に記録した前回高値から20%%以上下落しました。\n\n前回高値: %.0f 円 (%s)\n現在の価格: %.0f 円\n高値からの下落率: -%.1f%%\n\n至急チャートを確認してください。", highDate, highPrice, highDate, currentPrice, dropPercent)
			msg := []byte(subject + bodyMsg)

			auth := smtp.PlainAuth("", from, password, "smtp.gmail.com")
			err = smtp.SendMail("smtp.gmail.com:587", auth, from, []string{to}, msg)
			if err != nil {
				fmt.Println("メール送信に失敗しました:", err)
			} else {
				fmt.Println("✨ アラートメールを送信しました！")
			}
		} else {
			dropPercent := ((highPrice - currentPrice) / highPrice) * 100
			fmt.Printf("✅ 現在は前回高値（%s）から -%.1f%% の位置です。（アラート範囲外）\n", highDate, dropPercent)
		}
	}

	// 4. 新しい最高値と日付をクラウドのバケットに上書き保存する
	saveContent := fmt.Sprintf("%.0f,%s", highPrice, highDate)
	wc := client.Bucket(bucketName).Object(objectName).NewWriter(ctx)
	_, _ = wc.Write([]byte(saveContent))
	_ = wc.Close()
	fmt.Println("💾 クラウドの最高値データを更新しました。")
}
