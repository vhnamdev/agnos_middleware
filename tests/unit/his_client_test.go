package unit

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vuhoangnam/agnos-middleware/internal/dto"
	"github.com/vuhoangnam/agnos-middleware/internal/service"
)

func TestHISClient_FetchFromHospital(t *testing.T) {
	t.Run("Positive: Fetch Success", func(t *testing.T) {
		mockResponse := dto.HISPatientResponse{
			FirstNameEN: "Nam",
			LastNameEN:  "Vu",
			PatientHN:   "HN123",
			NationalID:  "123456789",
		}

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Contains(t, r.URL.Path, "/patient/search/123456789") 
			w.WriteHeader(http.StatusOK)                       
			json.NewEncoder(w).Encode(mockResponse)
		}))
		defer server.Close()


		client := service.NewHISCLient(server.URL)

		res, err := client.FetchFromHospital(context.Background(), "123456789")

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, "Nam", res.FirstNameEN)
		assert.Equal(t, "HN123", res.PatientHN)
	})

	t.Run("Negative: Hospital API Returns 404", func(t *testing.T) {

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()

		client := service.NewHISCLient(server.URL)
		res, err := client.FetchFromHospital(context.Background(), "unknown_id")

		assert.Error(t, err)
		assert.Nil(t, res)
		assert.Contains(t, err.Error(), "Can not get data from hospital HIS System")
	})

	t.Run("Negative: Invalid JSON Response", func(t *testing.T) {

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("invalid-json-content"))
		}))
		defer server.Close()

		client := service.NewHISCLient(server.URL)
		res, err := client.FetchFromHospital(context.Background(), "123")

		assert.Error(t, err)
		assert.Nil(t, res)
	})

	t.Run("Negative: Network Connection Error", func(t *testing.T) {

		client := service.NewHISCLient("http://invalid-url-that-does-not-exist")

		res, err := client.FetchFromHospital(context.Background(), "123")

		assert.Error(t, err)
		assert.Nil(t, res)
	})
}
