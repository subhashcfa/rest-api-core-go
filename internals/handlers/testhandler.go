package handlers

import (
	"net/http"

	"github.com/subhashcfa/internals/repositories"
	"github.com/subhashcfa/internals/services"
	responses "github.com/subhashcfa/internals/utils/response"
)

func TestRoute(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(5 << 20) // 5MB
	if err != nil {
		http.Error(w, "File too large", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("image") // here we get file
	if err != nil {
		http.Error(w, "No file uploaded", http.StatusBadRequest)
		return
	}

	defer file.Close()

	repo := repositories.NewTestRepository()
	service := services.NewTestService(repo)

	test, err := service.CreateTest(
		r.Context(),
		file,
		header,
		r.FormValue("name"),
		r.FormValue("email"),
		r.FormValue("age"),
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	responses.SendJSONResponse(w, http.StatusCreated, "Data added successfully", test)

	// // buffer check also implenented
	// buffer := make([]byte, 512)
	// _, err = file.Read(buffer)
	// if err != nil {
	// 	http.Error(w, "Invalid file", http.StatusBadRequest)
	// 	return
	// }
	// fileType := http.DetectContentType(buffer)

	// file.Seek(0, 0)

	// // Validate image type
	// allowedTypes := map[string]bool{
	// 	"image/jpeg": true,
	// 	"image/png":  true,
	// }
	// fileType = handler.Header.Get("Content-Type")
	// if !allowedTypes[fileType] {
	// 	http.Error(w, "Invalid image type", http.StatusBadRequest)
	// 	return
	// }

	// // Create upload directory
	// uploadDir := "./uploads/profiles"
	// os.MkdirAll(uploadDir, os.ModePerm)

	// // Unique filename
	// fileName := fmt.Sprintf("%d_%s", time.Now().Unix(), handler.Filename)
	// filePath := filepath.Join(uploadDir, fileName)

	// dst, err := os.Create(filePath)
	// if err != nil {
	// 	http.Error(w, "Failed to save image", http.StatusInternalServerError)
	// 	return
	// }
	// defer dst.Close()
	// _, err = io.Copy(dst, file)
	// if err != nil {
	// 	http.Error(w, "Failed to save image", http.StatusInternalServerError)
	// 	return
	// }

	// testuser := modals.Test{}
	// age := r.FormValue("age")
	// intAge, error := strconv.Atoi(age)
	// if error != nil {
	// 	log.Fatal(error)
	// }

	// testuser.Name = r.FormValue("name")
	// testuser.Email = r.FormValue("email")
	// testuser.Age = intAge
	// testuser.Image = fileName
	// collection := config.Client.Database("testdb").Collection("test") // it use in which collection we have to use to insert data
	// ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	// defer cancel()

	// saveData, err := collection.InsertOne(ctx, testuser)
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// response := map[string]interface{}{
	// 	"id":    saveData.InsertedID,
	// 	"name":  testuser.Name,
	// 	"email": testuser.Email,
	// 	"age":   testuser.Age,
	// 	"image": testuser.Image,
	// }

	// responses.SendJSONResponse(w, http.StatusCreated, "Data added successfully", response)
}

// func TestRoute(w http.ResponseWriter, r *http.Request) {
// 	err := r.ParseMultipartForm(5 << 20) // 5MB
// 	if err != nil {
// 		http.Error(w, "File too large", http.StatusBadRequest)
// 		return
// 	}

// 	file, handler, err := r.FormFile("image") // here we get file
// 	if err != nil {
// 		http.Error(w, "No file uploaded", http.StatusBadRequest)
// 		return
// 	}

// 	defer file.Close()

// 	// buffer check also implenented
// 	buffer := make([]byte, 512)
// 	_, err = file.Read(buffer)
// 	if err != nil {
// 		http.Error(w, "Invalid file", http.StatusBadRequest)
// 		return
// 	}
// 	fileType := http.DetectContentType(buffer)

// 	file.Seek(0, 0)

// 	// Validate image type
// 	allowedTypes := map[string]bool{
// 		"image/jpeg": true,
// 		"image/png":  true,
// 	}
// 	fileType = handler.Header.Get("Content-Type")
// 	if !allowedTypes[fileType] {
// 		http.Error(w, "Invalid image type", http.StatusBadRequest)
// 		return
// 	}

// 	// Create upload directory
// 	uploadDir := "./uploads/profiles"
// 	os.MkdirAll(uploadDir, os.ModePerm)

// 	// Unique filename
// 	fileName := fmt.Sprintf("%d_%s", time.Now().Unix(), handler.Filename)
// 	filePath := filepath.Join(uploadDir, fileName)

// 	dst, err := os.Create(filePath)
// 	if err != nil {
// 		http.Error(w, "Failed to save image", http.StatusInternalServerError)
// 		return
// 	}
// 	defer dst.Close()
// 	_, err = io.Copy(dst, file)
// 	if err != nil {
// 		http.Error(w, "Failed to save image", http.StatusInternalServerError)
// 		return
// 	}

// 	testuser := modals.Test{}
// 	age := r.FormValue("age")
// 	intAge, error := strconv.Atoi(age)
// 	if error != nil {
// 		log.Fatal(error)
// 	}

// 	testuser.Name = r.FormValue("name")
// 	testuser.Email = r.FormValue("email")
// 	testuser.Age = intAge
// 	testuser.Image = fileName
// 	collection := config.Client.Database("testdb").Collection("test") // it use in which collection we have to use to insert data
// 	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
// 	defer cancel()

// 	saveData, err := collection.InsertOne(ctx, testuser)
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	response := map[string]interface{}{
// 		"id":    saveData.InsertedID,
// 		"name":  testuser.Name,
// 		"email": testuser.Email,
// 		"age":   testuser.Age,
// 		"image": testuser.Image,
// 	}

// 	responses.SendJSONResponse(w, http.StatusCreated, "Data added successfully", response)
// }
