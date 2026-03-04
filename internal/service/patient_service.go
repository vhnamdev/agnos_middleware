package service

import (
	"context"
	"net/http"
	"sync"

	"github.com/vuhoangnam/agnos-middleware/internal/dto"
	"github.com/vuhoangnam/agnos-middleware/internal/model"
	"github.com/vuhoangnam/agnos-middleware/internal/repository"
	"github.com/vuhoangnam/agnos-middleware/pkg/apperr"
)

type PatientService interface {
	Search(ctx context.Context, hospital string, searchPattern dto.SearchPatient) ([]*dto.HISPatientResponse, error)
}

type patientService struct {
	patientRepo repository.PatientRepository
	hisClient   HISClient
}

func NewPatientService(patientRepo repository.PatientRepository, hisClient HISClient) PatientService {
	return &patientService{
		patientRepo: patientRepo,
		hisClient:   hisClient,
	}
}

// Search retrieves patient records from the local database and enriches them
// by concurrently fetching real-time data from the external HIS system
func (p *patientService) Search(ctx context.Context, hospital string, searchPattern dto.SearchPatient) ([]*dto.HISPatientResponse, error) {

	// Search patients in local database
	patients, err := p.patientRepo.Search(ctx, hospital, searchPattern)

	if err != nil {
		return nil, apperr.Wrap(err, http.StatusInternalServerError, "Can not get patients")
	}

	// Return not found if local DB does not have data
	if len(patients) == 0 {
		return nil, apperr.NotFound("Patients are not found")
	}

	// Create result array with range is equal with patients's length
	// This technique help Goroutine overwrite all data(avoid Race Condition)
	result := make([]*dto.HISPatientResponse, len(patients))

	// Create a WaitGroup to act as an "attendance register"
	// Its task is to ensure the main thread does not terminate prematurely
	// while the goroutines are still calling the external HIS API
	var wg sync.WaitGroup

	// Configure the Semaphore pattern to limit the number of requests to the HIS to a maximum of 10 at a time
	// To avoid overloading (DDoS) the partner hospital's HIS system
	// I use structs because they don't consume as much RAM as ints or booleans
	// Here, I only need a counter and don't need to worry about the contents of the channel
	sem := make(chan struct{}, 10)

	// Use for loop to get index and value in patients
	for i, patient := range patients {

		// Increase WaitGroup's counter by 1 before launching a new Goroutine
		wg.Add(1)

		// It occupies one slot to run
		// If there are already 10 threads running, the 11th thread will have to wait here
		sem <- struct{}{}

		// Goroutine
		go func(idx int, pt *model.Patient) {

			// If Goroutine complete task, -1 in wait group and release 1 slot in channel
			defer wg.Done()
			defer func() { <-sem }()

			// Get id
			id := pt.NationalID

			if id == "" {
				id = pt.PassportID
			}

			// Call api
			hisPatient, err := p.hisClient.FetchFromHospital(ctx, id)

			if err == nil {
				result[idx] = hisPatient
			}
		}(i, patient)

	}
	wg.Wait()

	// Filter results nil
	var finalResult []*dto.HISPatientResponse
	for _, res := range result {
		if res != nil {
			finalResult = append(finalResult, res)
		}
	}

	// If local database has data but all api calls from HIS failed
	if len(finalResult) == 0 {
		return nil, apperr.Wrap(nil, http.StatusBadGateway, "Cannot get data from HIS system")
	}
	return finalResult, nil
}
