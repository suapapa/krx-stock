package get_krx_listed_info_service

import "fmt"

// Resp represents the complete response structure from KRX API
type Resp struct {
	Response *Response `json:"response"`
}

// Response contains the header and body of the API response
type Response struct {
	Header *Header `json:"header"`
	Body   *Body   `json:"body"`
}

// Header contains the result information
type Header struct {
	ResultCode string `json:"resultCode"`
	ResultMsg  string `json:"resultMsg"`
}

// Body contains the main data content
type Body struct {
	NumOfRows  int    `json:"numOfRows"`
	PageNo     int    `json:"pageNo"`
	TotalCount int    `json:"totalCount"`
	Items      *Items `json:"items"`
}

// Items contains the list of stock items
type Items struct {
	Item []*Item `json:"item"`
}

// Item represents a single stock listing
type Item struct {
	BasDt   string `json:"basDt"`   // 기준일자
	SrtnCd  string `json:"srtnCd"`  // 단축코드
	IsinCd  string `json:"isinCd"`  // ISIN코드
	MrktCtg string `json:"mrktCtg"` // 시장구분
	ItmsNm  string `json:"itmsNm"`  // 종목명
	Crno    string `json:"crno"`    // 법인등록번호
	CorpNm  string `json:"corpNm"`  // 기업명
}

func (r *Resp) CheckError() error {
	if r.Response.Header.ResultCode != "00" {
		return fmt.Errorf("error: %s", r.Response.Header.ResultMsg)
	}
	return nil
}

var (
	ErrItemsIsNil   = fmt.Errorf("items is nil")
	ErrItemsIsEmpty = fmt.Errorf("items is empty")
)

func (r *Resp) GetItems() ([]*Item, error) {
	if r.Response.Body == nil || r.Response.Body.Items == nil {
		return nil, ErrItemsIsNil
	}

	if len(r.Response.Body.Items.Item) == 0 {
		return nil, ErrItemsIsEmpty
	}

	// // TBU: 페이지 처리 필요
	// if len(r.Response.Body.Items.Item) != r.Response.Body.TotalCount {
	// 	return nil, fmt.Errorf("items count mismatch: %d != %d", len(r.Response.Body.Items.Item), r.Response.Body.TotalCount)
	// }

	return r.Response.Body.Items.Item, nil
}

func (r *Resp) GetTotalCount() int {
	return r.Response.Body.TotalCount
}
