package handlers

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

var ContentDir string
var IndexHTMLFIle string

func init() {
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	IndexHTMLFIle = filepath.Join(dir, "index.html")
	x := filepath.Join(dir, "content")
	err = os.Mkdir(x, 0775)
	if err != nil && !os.IsExist(err) {
		panic(err)
	}
	ContentDir = x
}

func GetHTML(w http.ResponseWriter, r *http.Request) {
	file, err := os.Open(IndexHTMLFIle)
	if err != nil {
		http.Error(w, "file not open", http.StatusInternalServerError)
		return
	}
	defer file.Close()
	w.Header().Set("Content-Type", "text/html; charset=UTF-8")
	w.WriteHeader(200)
	io.Copy(w, file)
}

func ParsForm(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 20<<20)
	err := r.ParseMultipartForm(20 << 20)
	if err != nil {
		http.Error(w, "file not open", http.StatusInternalServerError)
		return
	}
	files := r.MultipartForm.File["myFile"]
	if len(files) == 0 {
		http.Error(w, "Invalid multipart data", 400)
		return
	}
	wkDir, err := os.OpenRoot(ContentDir)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer wkDir.Close()
	var resp bytes.Buffer
	for _, header := range files {
		if !func() bool {
			var bufer bytes.Buffer
			file, err := header.Open()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return false
			}
			defer file.Close()
			_, err = io.Copy(&bufer, file)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return false
			}
			fileName := fmt.Sprintf("%s%s", time.Now().UTC().String(), filepath.Ext(header.Filename))
			contFile, err := wkDir.Create(fileName)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return false
			}
			defer contFile.Close()
			_, err = contFile.Write(bufer.Bytes())
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return false
			}
			morsOrStr := service.Parse(bufer.String())
			_, err = resp.Write(morsOrStr)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return false
			}
			return true
		}() {
			return
		}
	}
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(200)
	w.Write(resp.Bytes())

}
