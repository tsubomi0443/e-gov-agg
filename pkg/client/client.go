package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"e-gov-agg/pkg/models"
)

// Client e-gov法令APIクライアント
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient 新しいクライアントを作成
func NewClient() *Client {
	return &Client{
		baseURL: "https://laws.e-gov.go.jp/api/2",
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// FetchLawList 法令一覧を取得
func (c *Client) FetchLawList(lawType models.LawType) (*models.LawListResponse, error) {
	url := fmt.Sprintf("%s/laws?type=%d", c.baseURL, lawType)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("リクエストの作成に失敗しました: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("リクエストの送信に失敗しました: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("APIリクエストが失敗しました (ステータスコード: %d, レスポンス: %s)", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("レスポンスの読み取りに失敗しました: %w", err)
	}

	var response models.LawListResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("JSONのパースに失敗しました: %w", err)
	}

	if !response.IsSuccess() {
		return nil, fmt.Errorf("APIエラー: コード=%s, メッセージ=%s", response.DataRoot.Result.Code, response.DataRoot.Result.Message)
	}

	return &response, nil
}
