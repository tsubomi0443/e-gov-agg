package fetcher

import (
	"fmt"
	"sync"

	"e-gov-agg/pkg/client"
	"e-gov-agg/pkg/models"
)

// Fetcher 法令フェッチャー
type Fetcher struct {
	client *client.Client
}

// NewFetcher 新しいフェッチャーを作成
func NewFetcher() *Fetcher {
	return &Fetcher{
		client: client.NewClient(),
	}
}

// FetchAllLawNumbers 全種別の法令番号を並列で取得
func (f *Fetcher) FetchAllLawNumbers() ([]string, error) {
	lawTypes := []models.LawType{
		models.LawTypeAll,
		models.LawTypeConstitution,
		models.LawTypeCabinetOrder,
		models.LawTypeMinistryOrder,
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	var allLawNumbers []string
	var firstError error

	for _, lawType := range lawTypes {
		wg.Add(1)
		go func(lt models.LawType) {
			defer wg.Done()
			
			response, err := f.client.FetchLawList(lt)
			if err != nil {
				mu.Lock()
				if firstError == nil {
					firstError = fmt.Errorf("%sの取得に失敗しました: %w", lt.String(), err)
				}
				mu.Unlock()
				return
			}

			lawNumbers := extractLawNumbers(response)
			mu.Lock()
			allLawNumbers = append(allLawNumbers, lawNumbers...)
			mu.Unlock()
		}(lawType)
	}

	wg.Wait()

	if firstError != nil {
		return nil, firstError
	}

	return allLawNumbers, nil
}

// FetchLawNumbersByType 指定した種別の法令番号を取得
func (f *Fetcher) FetchLawNumbersByType(lawType models.LawType) ([]string, error) {
	response, err := f.client.FetchLawList(lawType)
	if err != nil {
		return nil, err
	}

	return extractLawNumbers(response), nil
}

// extractLawNumbers レスポンスから法令番号のみを抽出
func extractLawNumbers(response *models.LawListResponse) []string {
	laws := response.DataRoot.ApplData.LawNameList
	numbers := make([]string, 0, len(laws))
	
	for _, law := range laws {
		if law.Number != "" {
			numbers = append(numbers, law.Number)
		}
	}
	
	return numbers
}
