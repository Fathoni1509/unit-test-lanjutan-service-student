package service

import (
	"errors"
	"session-9/model"
	"session-9/repository"
	"session-9/utils"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// func newTestService(initial []model.Student) (*StudentService, *repository.MockStudentRepository) {
// 	repo := &repository.MockStudentRepository{Students: initial}
// 	svc := NewStudentService(repo)
// 	return svc, repo
// }

// func TestStudentService_Create(t *testing.T) {
// 	svc, repo := newTestService([]model.Student{})

// 	created, err := svc.Create(model.Student{
// 		Name: "Budi",
// 		Age:  20,
// 	})
// 	if err != nil {
// 		t.Fatalf("Create returned error: %v", err)
// 	}

// 	if created.ID != 1 {
// 		t.Errorf("expected ID 1, got %d", created.ID)
// 	}
// 	if created.Name != "Budi" {
// 		t.Errorf("expected Name Budi, got %s", created.Name)
// 	}

// 	if len(repo.Students) != 1 {
// 		t.Fatalf("expected repo to have 1 student, got %d", len(repo.Students))
// 	}
// }

// func TestStudentService_GetByID_Found(t *testing.T) {
// 	initial := []model.Student{
// 		{ID: 1, Name: "Andi", Age: 21},
// 		{ID: 2, Name: "Siti", Age: 22},
// 	}
// 	svc, _ := newTestService(initial)

// 	st, err := svc.GetByID(2)
// 	if err != nil {
// 		t.Fatalf("GetByID returned error: %v", err)
// 	}

// 	if st.Name != "Siti" {
// 		t.Errorf("expected Name Siti, got %s", st.Name)
// 	}
// }

// func TestStudentService_GetByID_NotFound(t *testing.T) {
// 	initial := []model.Student{
// 		{ID: 1, Name: "Andi", Age: 21},
// 		{ID: 2, Name: "Siti", Age: 22},
// 	}
// 	svc, _ := newTestService(initial)

// 	_, err := svc.GetByID(999)
// 	if err == nil {
// 		t.Fatalf("expected error, got nil")
// 	}

// 	if err != utils.ErrNotFound {
// 		t.Fatalf("expected ErrNotFound, got %v", err)
// 	}
// }

// func TestStudentService_GetByID_fileError(t *testing.T) {
// 	svc, _ := newTestService([]model.Student{})

// 	_, err := svc.GetByID(1)
// 	if err == nil {
// 		t.Fatalf("expected error, got nil")
// 	}

// 	if err != utils.ErrFile {
// 		t.Fatalf("expected error file, got %v", err)
// 	}
// }

func newTestService() (*StudentService, *repository.MockStudentRepository) {
	mokeRepo := new(repository.MockStudentRepository)
	service := NewStudentService(mokeRepo)
	return service, mokeRepo
}

// func TestStudent_Create(t *testing.T) {
// 	service, repo := newTestService([]model.Student{})

// 	created, err := service.Create(model.Student{
// 		Name: "Rudi",
// 		Age:  20,
// 	})

// 	if err != nil {
// 		t.Fatalf("Created returned error: %v", err)
// 	}

// 	if created.ID != 1 {
// 		t.Errorf("expected ID 1, got %d", created.ID)
// 	}

// 	if created.Name != "Rudi" {
// 		t.Errorf("expected Name Budi, got %s", created.Name)
// 	}

// 	if len(repo.Students) != 1 {
// 		t.Fatalf("expected repo to have 1 student, got %d", len(repo.Students))
// 	}
// }

func TestStudentService_GetAll_Found(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
		{ID: 2, Name: "Siti", Age: 22},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()

	st, err := svc.GetAll()
	if err != nil {
		t.Fatalf("GetByID returned error: %v", err)
	}

	if len(st) != len(initial) {
        t.Errorf("expected %d students, got %d", len(initial), len(st))
    }

	assert.NoError(t,err)
	assert.Equal(t, initial, st)

	repo.AssertExpectations(t)
}

func TestStudentService_GetAll_NotFound(t *testing.T) {
	initial := errors.New("connection failed")
	svc, repo := newTestService()
	repo.On("GetAll").Return([]model.Student{}, initial).Once()

	st, err := svc.GetAll()

	assert.Error(t,err)
	assert.Equal(t, initial, err)
	assert.Nil(t, st)

	repo.AssertExpectations(t)
}

func TestStudentService_GetByID_Found(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
		{ID: 2, Name: "Siti", Age: 22},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()

	st, err := svc.GetByID(2)
	if err != nil {
		t.Fatalf("GetByID returned error: %v", err)
	}

	if st.Name != "Siti" {
		t.Errorf("expected Name Siti, got %s", st.Name)
	}
}

func TestStudentService_GetByID_NotFound(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
		{ID: 2, Name: "Siti", Age: 22},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, utils.ErrFile).Once()

	_, err := svc.GetByID(999)

	assert.Error(t, err)
	assert.Equal(t, utils.ErrNotFound, err)

	repo.AssertExpectations(t)
}

// func TestStudentService_GetByID_NotFound(t *testing.T) {
// 	initial := []model.Student{
// 		{ID: 1, Name: "Andi", Age: 21},
// 		{ID: 2, Name: "Siti", Age: 22},
// 	}
// 	svc, repo := newTestService()
// 	repo.On("GetAll").Return(initial, utils.ErrFile).Once()

// 	_, err := svc.GetByID(999)
// 	if err == nil {
// 		t.Fatalf("expected error, got nil")
// 	}

// 	if err != utils.ErrNotFound {
// 		t.Fatalf("expected ErrNotFound, got %v", err)
// 	}
// }

func TestStudentService_GetByID_FileError(t *testing.T) {
	svc, repo := newTestService()
	repo.On("GetAll").Return([]model.Student{}, utils.ErrFile).Once()

	_, err := svc.GetByID(1)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if err != utils.ErrFile {
		t.Fatalf("expected error file, got %v", err)
	}
}

func TestStudentService_Create_Success(t *testing.T) {
	svc, repo := newTestService()

	existStudent := []model.Student{
		{ID: 1, Name: "Andi", Age: 20},
	}

	inputStudent := model.Student{Name: "Rudi", Age: 25}

	expectedData := []model.Student{
		{ID: 1, Name: "Andi", Age: 20},
		{ID: 2, Name: "Rudi", Age: 25},
	}

	repo.On("GetAll").Return(existStudent, nil).Once()
	repo.On("SaveAll").Return(expectedData, nil).Return(nil).Once()

	st, err := svc.Create(inputStudent)

	assert.NoError(t, err)
	assert.Equal(t, 2, st.ID)
	assert.Equal(t, "Rudi", st.Name)

	repo.AssertExpectations(t)
}

func TestStudentService_Create_Error_GetAll(t *testing.T) {
	svc, repo := newTestService()
	inputStudent := model.Student{Name: "Rudi", Age: 25}
	expectedErr := errors.New("read error")

	repo.On("GetAll").Return([]model.Student{}, expectedErr).Once()

	result, err := svc.Create(inputStudent)

	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
	assert.Equal(t, 0, result.ID)

	repo.AssertExpectations(t)
}

func TestStudentService_Creat_Error_SaveAll(t *testing.T) {
	svc, repo := newTestService()

	existStudent := []model.Student{}
	inputStudent := model.Student{Name: "Rudi", Age: 25}
	expectedErr := errors.New("write error")

	repo.On("GetAll").Return(existStudent, nil).Once()
	repo.On("SaveAll", mock.Anything).Return(expectedErr).Once()

	_, err := svc.Create(inputStudent)

	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)

	repo.AssertExpectations(t)
}

func TestStudentService_Update_Success(t *testing.T) {
	svc, repo := newTestService()

	initialData := []model.Student{
		{ID: 1, Name: "Andi", Age: 20},
		{ID: 2, Name: "Rudi", Age: 25},
	}

	inputUpdate := model.Student{Name: "Andika", Age: 24}

	repo.On("GetAll").Return(initialData, nil).Once()
	repo.On("SaveAll", mock.Anything).Return(nil).Once()

	result, err := svc.Update(1, inputUpdate)

	assert.NoError(t, err)
	assert.Equal(t, "Andika", result.Name)
	assert.Equal(t, 1, result.ID)

	repo.AssertExpectations(t)
}

func TestStudentService_Update_NotFound(t *testing.T) {
	svc, repo := newTestService()

	initialData := []model.Student{
		{ID: 1, Name: "Andi", Age: 20},
	}

	inputUpdate := model.Student{Name: "Budiman", Age: 24}

	repo.On("GetAll").Return(initialData, nil).Once()

	_, err := svc.Update(99, inputUpdate)

	assert.Error(t, err)
	assert.Equal(t, utils.ErrNotFound, err)

	repo.AssertExpectations(t)
}