package services

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/subhashcfa/internals/modals"
	"github.com/subhashcfa/internals/repositories"
)

type TestService struct {
	Repo *repositories.TestRepository
}

func NewTestService(repo *repositories.TestRepository) *TestService {
	log.Printf("Repository: %+v\n", repo)
	return &TestService{Repo: repo}
}

func (s *TestService) CreateTest(
	ctx context.Context,
	file multipart.File,
	header *multipart.FileHeader,
	name, email, ageStr string,
) (*modals.Test, error) {

	// Validate fields
	if name == "" || email == "" {
		return nil, errors.New("name and email are required")
	}

	age, err := strconv.Atoi(ageStr)
	if err != nil {
		return nil, errors.New("invalid age")
	}

	// Validate file type
	buffer := make([]byte, 512)
	file.Read(buffer)
	file.Seek(0, 0)

	fileType := http.DetectContentType(buffer)
	if fileType != "image/jpeg" && fileType != "image/png" {
		return nil, errors.New("invalid image type")
	}

	// Save file
	uploadDir := "./uploads/profiles"
	os.MkdirAll(uploadDir, os.ModePerm)

	fileName := fmt.Sprintf("%d%s", time.Now().Unix(), filepath.Ext(header.Filename))
	filePath := filepath.Join(uploadDir, fileName)

	dst, err := os.Create(filePath)
	if err != nil {
		return nil, err
	}
	defer dst.Close()

	_, err = io.Copy(dst, file)
	if err != nil {
		return nil, err
	}

	test := modals.Test{
		Name:  name,
		Email: email,
		Age:   age,
		Image: fileName,
	}

	_, err = s.Repo.Insert(ctx, test)
	if err != nil {
		return nil, err
	}

	return &test, nil
}
