package main

import (
	"log"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	krx "github.com/suapapa/krx-stock/pkg/data_go_kr/get_krx_listed_info_service"
)

func main() {
	// .env 파일 로드
	if err := godotenv.Load("config/.env"); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	apiKey := os.Getenv("DATA_GO_KR_API_KEY")
	if apiKey == "" {
		log.Fatal("DATA_GO_KR_API_KEY environment variable is required")
	}

	svc := krx.NewService(apiKey)

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	r.GET("/search", func(c *gin.Context) {
		key := c.Query("key")
		if key == "" {
			c.JSON(400, gin.H{"error": "key query parameter is required"})
			return
		}

		items, err := svc.LikeItemName(key)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		respItems := make(RespItems, len(items))
		for i, item := range items {
			respItems[i] = RespItem{
				Ticker: strings.TrimPrefix(item.SrtnCd, "A"),
				Name:   item.ItmsNm,
				Isin:   item.IsinCd,
				Market: item.MrktCtg,
			}
		}
		c.JSON(200, respItems)
	})

	r.Run(":8080")
}

type RespItem struct {
	Ticker string `json:"ticker"` // 단축코드
	Name   string `json:"name"`   // 종목명
	Isin   string `json:"isin"`   // ISIN코드
	Market string `json:"market"` // 시장구분
}

type RespItems []RespItem
