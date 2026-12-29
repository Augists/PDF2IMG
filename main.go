/*
 * Author: Augists
 * Date: 2022-1-18
 * Description:
 *    Convert PDF to images
 *    Execute on Web
 *    Based on pdftoppm on linux
 * Contact: augists.top
 */

package main

import (
	"crypto/md5"
	"fmt"
	"html/template"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

var DEBUG_PRINT bool = true

func main() {
	// https://studygolang.com/articles/9121
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/", index)
	http.HandleFunc("/upload", upload)
	http.HandleFunc("/convert", convert)
	http.HandleFunc("/download", download)

	// PDF2IMG: 7219(P2IG)
	fmt.Println("Listening on http://localhost:7219")
	log.Fatal(http.ListenAndServe(":7219", nil))
}

/*
 * Handle index page
 *    template path: ./tmpl/index.html
 */
func index(w http.ResponseWriter, r *http.Request) {
	if DEBUG_PRINT {
		debugFuncPrint("Index", r)
	}
	t, err := template.ParseFiles("./tmpl/index.html")
	if err != nil {
		panic(err)
	}
	t.Execute(w, nil)
}

/*
 * Handle upload page
 *    template path: ./tmpl/upload.html
 *    TODO: beautify upload file button
 */
func upload(w http.ResponseWriter, r *http.Request) {
	if DEBUG_PRINT {
		debugFuncPrint("Upload", r)
	}
	crutime := time.Now().Unix()
	h := md5.New()
	io.WriteString(h, strconv.FormatInt(crutime, 10))
	token := fmt.Sprintf("%x", h.Sum(nil))

	t, err := template.ParseFiles("./tmpl/upload.html")
	if err != nil {
		panic(err)
	}
	t.Execute(w, token)
}

// A private working directory keeps concurrent conversions of the same file separate.
func convert(w http.ResponseWriter, r *http.Request) {
	file, _, err := r.FormFile("uploadfile")
	if err != nil {
		http.Error(w, "Missing PDF upload", http.StatusBadRequest)
		return
	}
	defer file.Close()

	if err := os.MkdirAll("upload", 0700); err != nil {
		http.Error(w, "Cannot prepare upload directory", http.StatusInternalServerError)
		return
	}
	dir, err := os.MkdirTemp("upload", "images-")
	if err != nil {
		http.Error(w, "Cannot prepare conversion", http.StatusInternalServerError)
		return
	}
	defer os.RemoveAll(dir)

	pages := filepath.Join(dir, "pages")
	if err := os.Mkdir(pages, 0700); err != nil {
		http.Error(w, "Cannot prepare output directory", http.StatusInternalServerError)
		return
	}

	// Read the PDF from stdin so its original name never determines a server path.
	render := exec.CommandContext(r.Context(), "pdftoppm", "-jpeg", "-", filepath.Join(pages, "page"))
	render.Stdin = file
	if err := render.Run(); err != nil {
		log.Printf("PDF conversion failed: %v", err)
		http.Error(w, "PDF conversion failed", http.StatusInternalServerError)
		return
	}

	archive := filepath.Join(dir, "images.tar.gz")
	pack := exec.CommandContext(r.Context(), "tar", "-czf", archive, "-C", pages, ".")
	if err := pack.Run(); err != nil {
		log.Printf("Archive creation failed: %v", err)
		http.Error(w, "Cannot create archive", http.StatusInternalServerError)
		return
	}

	t, err := template.ParseFiles("./tmpl/convert.html")
	if err != nil {
		http.Error(w, "Cannot render download page", http.StatusInternalServerError)
		return
	}
	name := filepath.Base(dir) + ".tar.gz"
	path := filepath.Join("upload", name)
	if err := os.Rename(archive, path); err != nil {
		http.Error(w, "Cannot publish archive", http.StatusInternalServerError)
		return
	}
	if err := t.Execute(w, name); err != nil {
		os.Remove(path)
		log.Printf("Download page failed: %v", err)
	}
}

func download(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Use GET to download", http.StatusMethodNotAllowed)
		return
	}
	name := r.FormValue("fn")
	if filepath.Base(name) != name || !strings.HasSuffix(name, ".tar.gz") {
		http.Error(w, "Invalid archive name", http.StatusBadRequest)
		return
	}
	path := filepath.Join("upload", name)
	f, err := os.Open(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	w.Header().Set("Content-Type", "application/gzip")
	if _, err := io.Copy(w, f); err != nil {
		log.Printf("Download failed: %v", err)
		return
	}
	os.Remove(path)
}

/*
 * Output debug information for function to stdout
 */
func debugFuncPrint(funcName string, r *http.Request) {
	fmt.Println(funcName)
	fmt.Println("\tmethod:", r.Method)
	fmt.Println("\tpath:", r.URL.Path)
	fmt.Println("\tscheme:", r.URL.Scheme)
	fmt.Println("\t", r.Form)
	fmt.Println("\t", r.Form["url_long"])
}
