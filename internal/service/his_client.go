package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/vuhoangnam/agnos-middleware/internal/dto"
	"github.com/vuhoangnam/agnos-middleware/pkg/apperr"
)

type HISClient interface {
	FetchFromHospital(ctx context.Context, id string) (*dto.HISPatientResponse, error)
}

type hISClient struct {
	baseURL string
}

func NewHISCLient(baseURL string) HISClient {
	return &hISClient{
		baseURL: baseURL,
	}
}

// FetchFromHospital calls the external HIS API to retrieve patient details by national_id or passport_id
func (h *hISClient) FetchFromHospital(ctx context.Context, id string) (*dto.HISPatientResponse, error) {


	url := fmt.Sprintf("%s/patient/search/%s", h.baseURL, id)


	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)	


	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		return nil, err
	}

	
	defer resp.Body.Close()

	// Map non-200 HTTP responses from the external HIS to an internal BadRequest error
	if resp.StatusCode != http.StatusOK {
		return nil, apperr.BadRequest("Can not get data from hospital HIS System")
	}	
	

	result := &dto.HISPatientResponse{}

	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return nil, err
	}

	return result, nil

}
