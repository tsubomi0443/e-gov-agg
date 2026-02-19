package models

// LawType 法令種別を表す定数
const (
	LawTypeAll           LawType = 1 // 全法令
	LawTypeConstitution  LawType = 2 // 憲法・法律
	LawTypeCabinetOrder  LawType = 3 // 政令・勅令
	LawTypeMinistryOrder LawType = 4 // 府省令・規則
)

// LawType 法令種別の型
type LawType int

// String 法令種別の文字列表現
func (lt LawType) String() string {
	switch lt {
	case LawTypeAll:
		return "全法令"
	case LawTypeConstitution:
		return "憲法・法律"
	case LawTypeCabinetOrder:
		return "政令・勅令"
	case LawTypeMinistryOrder:
		return "府省令・規則"
	default:
		return "不明"
	}
}

// Law 法令情報を表す構造体
type Law struct {
	ID                string `json:"Id"`                 // 法令ID
	Number            string `json:"LawNo"`              // 法令番号
	Name              string `json:"LawName"`            // 法令名称
	NameKana          string `json:"LawNameKana"`        // 法令名読み
	PromulgationDate  string `json:"PromulgationDate"`   // 公布年月日
	EnforcementDate   string `json:"EnforcementDate"`    // 施行日
	AmendmentNo       string `json:"AmendNo"`            // 改正法令番号
	AmendmentName     string `json:"AmendName"`          // 改正法令名
}

// LawListResponse 法令一覧取得APIのレスポンス
type LawListResponse struct {
	DataRoot struct {
		Result struct {
			Code    string `json:"Code"`    // 処理結果コード
			Message string `json:"Message"` // メッセージ
		} `json:"Result"`
		ApplData struct {
			Category   string  `json:"Category"` // 法令種別
			LawNameList []Law  `json:"LawNameList"`
		} `json:"ApplData"`
	} `json:"DataRoot"`
}

// IsSuccess レスポンスが成功かどうかを判定
func (r *LawListResponse) IsSuccess() bool {
	return r.DataRoot.Result.Code == "0"
}
