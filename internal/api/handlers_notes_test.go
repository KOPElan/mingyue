package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KOPElan/mingyue/internal/store"
)

func noteAPI(t *testing.T) (string, func(string, string, string, io.Reader, bool, int) (http.Header, []byte)) {
	t.Helper()
	_, server, _, home := newMobileAuthTestServer(t)
	session := setupAdminCookie(t, server.URL)
	return home, func(method, route, contentType string, body io.Reader, auth bool, code int) (http.Header, []byte) {
		t.Helper()
		r, err := http.NewRequest(method, server.URL+"/api/v1/notes"+route, body)
		if err != nil {
			t.Fatal(err)
		}
		if auth {
			r.AddCookie(session)
		}
		if contentType != "" {
			r.Header.Set("Content-Type", contentType)
		}
		response, err := server.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		b, err := io.ReadAll(response.Body)
		if err != nil || response.StatusCode != code {
			t.Fatalf("%s %s expected %d got %d: %.250s %v", method, route, code, response.StatusCode, b, err)
		}
		return response.Header, b
	}
}

func TestNotesAPI(t *testing.T) {
	_, request := noteAPI(t)
	request("GET", "", "", nil, false, 401)
	request("POST", "/files", "", nil, false, 401)
	upload := func(name, body string, code int) store.NoteFile {
		t.Helper()
		var buffer bytes.Buffer
		w := multipart.NewWriter(&buffer)
		part, err := w.CreateFormFile("file", name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = io.WriteString(part, body); err != nil {
			t.Fatal(err)
		}
		if err = w.Close(); err != nil {
			t.Fatal(err)
		}
		_, raw := request("POST", "/files", w.FormDataContentType(), &buffer, true, code)
		var f store.NoteFile
		if code == 200 {
			if err = json.Unmarshal(raw, &f); err != nil || f.ID == 0 {
				t.Fatal(string(raw), err)
			}
		}
		return f
	}
	upload("empty.txt", "", 400)
	upload("large.txt", strings.Repeat("x", store.MaxNoteFileBytes+1), 413)
	bad := upload("../sample.html", "<script>alert(1)</script>", 200)
	if bad.Name != "sample.html" {
		t.Fatal(bad)
	}
	headers, _ := request("GET", fmt.Sprintf("/files/%d?preview=1", bad.ID), "", nil, true, 200)
	if !strings.HasPrefix(headers.Get("Content-Disposition"), "attachment;") || headers.Get("Content-Type") != "application/octet-stream" {
		t.Fatal(headers)
	}
	png := "\x89PNG\r\n\x1a\nimage"
	file := upload("截图.png", png, 200)
	url := fmt.Sprintf("/files/%d", file.ID)
	request("GET", url, "", nil, false, 401)
	headers, contents := request("GET", url+"?preview=1", "", nil, true, 200)
	if string(contents) != png || headers.Get("Content-Type") != "image/png" || !strings.Contains(headers.Get("Cache-Control"), "no-store") {
		t.Fatal(headers)
	}
	const route = "/0123456789abcdeffedcba9876543210"
	body := fmt.Sprintf(`{"title":"","revision":0,"archived":false,"pinned":true,"blocks":[{"kind":"text","text":"计划"},{"kind":"file","file_id":%d},{"kind":"check","text":"行程","checked":true}]}`, file.ID)
	request("PUT", route, "application/json", strings.NewReader(body), false, 401)
	request("PUT", route, "application/json", strings.NewReader(body), true, 200)
	request("PUT", route, "application/json", strings.NewReader(strings.Replace(body, "计划", "stale", 1)), true, 409)
	h, res := request("GET", route, "", nil, true, 200)
	var n store.Note
	if err := json.Unmarshal(res, &n); err != nil || len(n.Files) != 1 || !n.Pinned || len(n.Blocks) != 3 || n.Revision != 1 || h.Get("Cache-Control") != "private, no-store" {
		t.Fatal(string(res), err)
	}
	_, res = request("GET", "?q=.png", "", nil, true, 200)
	if !bytes.Contains(res, []byte(`"completed":1`)) || bytes.Contains(res, []byte(`"blocks"`)) {
		t.Fatal(string(res))
	}
	request("DELETE", route+"?revision=2", "", nil, true, 409)
	request("DELETE", route+"?revision=1", "", nil, true, 204)
	request("GET", route, "", nil, true, 404)
	request("GET", url, "", nil, true, 404)
}

func TestNoteReferences(t *testing.T) {
	home, request := noteAPI(t)
	const route = "/0123456789abcdeffedcba9876543210"
	const download = route + "/references/0?revision=1"
	path := filepath.Join(home, "plan.txt")
	write := func(data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	input := store.NoteInput{Blocks: []store.NoteBlock{
		{Kind: "reference", Reference: &store.FileReference{Path: path, Name: "spoofed", Size: 123}},
		{Kind: "check", Text: "review"},
	}}
	save := func(status int) {
		t.Helper()
		raw, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		request("PUT", route, "application/json", bytes.NewReader(raw), true, status)
	}
	save(422) // A missing path cannot be attached.
	write("one")
	save(200)
	_, raw := request("GET", route, "", nil, true, 200)
	var n store.Note
	if err := json.Unmarshal(raw, &n); err != nil || len(n.Files) != 0 || len(n.Blocks) != 2 ||
		n.Blocks[0].Reference == nil || *n.Blocks[0].Reference != (store.FileReference{Path: path, Name: "plan.txt", Size: 3}) {
		t.Fatalf("invalid reference %s, %v", raw, err)
	}
	write("new contents")
	request("GET", download, "", nil, false, 401)
	request("HEAD", download, "", nil, false, 401)
	request("HEAD", download, "", nil, true, 200)
	request("GET", route+"/references/1?revision=1", "", nil, true, 404)
	request("GET", route+"/references/0", "", nil, true, 404)
	headers, data := request("GET", download, "", nil, true, 200)
	if string(data) != "new contents" || !strings.Contains(headers.Get("Cache-Control"), "no-store") ||
		!strings.HasPrefix(headers.Get("Content-Disposition"), "attachment;") {
		t.Fatal(headers, string(data))
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	request("GET", download, "", nil, true, 404)
	save(200) // Idempotent retry and checklist edits when the file is gone.
	input.Revision = 1
	input.Blocks[1].Checked = true
	save(200)
	write("restored")
	request("GET", download, "", nil, true, 404)
	request("GET", route+"/references/0?revision=2", "", nil, true, 200)
	input.Revision = 2
	input.Blocks = input.Blocks[1:]
	save(200)
	request("GET", route+"/references/0?revision=3", "", nil, true, 404)
	input.Revision = 3
	input.Blocks = n.Blocks
	save(200)
	request("DELETE", route+"?revision=4", "", nil, true, 204)
	request("GET", route+"/references/0?revision=4", "", nil, true, 404)
	if data, err := os.ReadFile(path); err != nil || string(data) != "restored" {
		t.Fatalf("original changed: %s %v", data, err)
	}
}
