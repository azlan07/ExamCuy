package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
)

func (e *env) raw(method, path, token string, body []byte, headers ...string) (*http.Response, []byte) {
	e.t.Helper()
	req, _ := http.NewRequest(method, e.url+path, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res, b
}

func (e *env) list(method, path, token string, body any) []obj {
	e.t.Helper()
	code, b := e.do(method, path, token, body)
	var out []obj
	if err := json.Unmarshal(b, &out); code >= 300 || err != nil {
		e.t.Fatalf("%s %s: %d %s", method, path, code, b)
	}
	return out
}

func TestSchoolFeatures(t *testing.T) {
	e := setup(t)
	teacher, _ := e.login("teacher@cuyexam.test", "password")
	siswa, _ := e.login("siswa@cuyexam.test", "password")
	admin, _ := e.login("admin@test.local", "password123")
	e.ok("POST", "/api/v1/users", admin, obj{"email": "guru2", "name": "Guru Dua", "role": "teacher", "password": "password123"})
	other, _ := e.login("guru2", "password123")

	t.Run("students log in with a NIS and belong to a class", func(t *testing.T) {
		e.t = t
		out := e.ok("POST", "/api/v1/users/import", admin, obj{"users": []obj{
			{"name": "Ani", "email": "10231", "password": "password123", "class_name": " 7  A "},
			{"name": "Budi", "email": "10232", "password": "password123", "class_name": "7 A"},
			{"name": "Cici", "email": "a b", "password": "password123"},
			{"name": "Dodi", "email": "10231", "password": "password123"},
		}})
		if out["created"] != 2.0 || len(out["failed"].([]any)) != 2 {
			t.Errorf("import: %v", out)
		}
		login := e.ok("POST", "/api/v1/auth/login", "", obj{"email": " 10231 ", "password": "password123"})
		if login["user"].(obj)["class_name"] != "7 A" {
			t.Errorf("login: %v", login["user"])
		}
		e.expect(403, "PATCH", "/api/v1/users/class", teacher, obj{"from": "7 A", "to": "8 A"})
		if n := e.ok("PATCH", "/api/v1/users/class", admin, obj{"from": "7 A", "to": "8 A"})["updated"]; n != 2.0 {
			t.Errorf("renamed %v", n)
		}
		if first := e.list("GET", "/api/v1/students", teacher, nil); len(first) != 3 || first[1]["class_name"] != "8 A" {
			t.Errorf("students: %v", first)
		}
	})

	id := func(login string) (id string) {
		_ = e.db.QueryRow(context.Background(), "SELECT id FROM users WHERE email = $1", login).Scan(&id)
		return
	}

	t.Run("passwords: reset, cards, own change", func(t *testing.T) {
		e.t = t
		ani, _ := e.login("10231", "password123")
		reset := obj{"email": "10231", "name": "Ani", "role": "student", "class_name": "8 A", "password": "barubaru1"}
		e.expect(403, "PUT", "/api/v1/users/"+id("10231"), teacher, reset)
		e.expect(400, "PUT", "/api/v1/users/"+id("10231"), admin, obj{"email": "10231", "name": "Ani", "role": "student", "password": "pendek"})
		e.ok("PUT", "/api/v1/users/"+id("10231"), admin, reset)
		e.expect(401, "GET", "/api/v1/exams", ani, nil)
		e.login("10231", "barubaru1")

		pick := obj{"user_ids": []string{id("10231"), id("10232"), id("guru2")}}
		e.expect(403, "POST", "/api/v1/users/cards", teacher, pick)
		cards := e.list("POST", "/api/v1/users/cards", admin, pick)
		if len(cards) != 2 || cards[0]["class_name"] != "8 A" {
			t.Fatalf("a card may only reset students: %v", cards)
		}
		for _, card := range cards {
			e.login(card["email"].(string), card["password"].(string))
		}
		e.login("guru2", "password123")

		e.expect(403, "POST", "/api/v1/auth/password", siswa, obj{"current_password": "password", "new_password": "barubaru1"})
		e.expect(400, "POST", "/api/v1/auth/password", other, obj{"current_password": "salah", "new_password": "barubaru1"})
		fresh := e.ok("POST", "/api/v1/auth/password", other, obj{"current_password": "password123", "new_password": "barubaru1"})
		e.expect(401, "GET", "/api/v1/exams", other, nil)
		other = fresh["token"].(string)
		e.expect(200, "GET", "/api/v1/exams", other, nil)
	})

	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 600)...)
	mp3 := append([]byte("ID3"), make([]byte, 5000)...)
	upload := func(body []byte) string {
		t.Helper()
		res, b := e.raw("POST", "/api/v1/media", teacher, body)
		var out struct{ URL string }
		if json.Unmarshal(b, &out); res.StatusCode != 201 {
			t.Fatalf("upload: %d %s", res.StatusCode, b)
		}
		return out.URL
	}

	t.Run("media is checked by content and served from this server", func(t *testing.T) {
		e.t = t
		for _, bad := range [][]byte{[]byte("<html><script>alert(1)</script>"), []byte("<svg xmlns='http://www.w3.org/2000/svg'/>"), {}} {
			if res, _ := e.raw("POST", "/api/v1/media", teacher, bad); res.StatusCode != 415 {
				t.Errorf("accepted %q: %d", bad, res.StatusCode)
			}
		}
		if res, _ := e.raw("POST", "/api/v1/media", siswa, png); res.StatusCode != 403 {
			t.Errorf("student upload: %d", res.StatusCode)
		}
		if res, _ := e.raw("POST", "/api/v1/media", teacher, append(png, make([]byte, 5<<20)...)); res.StatusCode != 413 {
			t.Errorf("oversized image: %d", res.StatusCode)
		}
		res, b := e.raw("GET", upload(png), "", nil)
		if res.Header.Get("Content-Type") != "image/png" || res.Header.Get("X-Content-Type-Options") != "nosniff" || !bytes.Equal(b, png) {
			t.Errorf("image: %v %d bytes", res.Header, len(b))
		}
		if res, b := e.raw("GET", upload(append(mp3, make([]byte, 3<<20)...)), "", nil, "Range", "bytes=0-9", "Accept-Encoding", "gzip"); res.StatusCode != 206 || len(b) != 10 {
			t.Errorf("audio seeking: %d %d bytes", res.StatusCode, len(b))
		}
		for _, p := range []string{"..%2f..%2fetc%2fpasswd", strings.Repeat("a", 32) + ".png", "x.png"} {
			if res, _ := e.raw("GET", "/api/media/"+p, "", nil); res.StatusCode != 404 {
				t.Errorf("%s: %d", p, res.StatusCode)
			}
		}
	})

	t.Run("school identity", func(t *testing.T) {
		e.t = t
		school := obj{"name": "SMP Contoh", "city": "Bandung", "logo_url": upload(png)}
		e.expect(403, "PUT", "/api/v1/school", teacher, school)
		e.expect(400, "PUT", "/api/v1/school", admin, obj{"name": "x", "logo_url": "https://example.com/spy.png"})
		e.ok("PUT", "/api/v1/school", admin, school)
		if got := e.ok("GET", "/api/v1/school", "", nil); got["name"] != "SMP Contoh" || got["logo_url"] != school["logo_url"] {
			t.Errorf("school: %v", got)
		}
	})

	t.Run("complex questions from bank to analysis", func(t *testing.T) {
		e.t = t
		e.expect(400, "POST", "/api/v1/questions", teacher, obj{"type": "multiple_response", "content": "q", "points": 4, "options": []obj{{"text": "a"}, {"text": "b"}}})
		e.expect(400, "POST", "/api/v1/questions", teacher, obj{"type": "true_false", "content": "q", "points": 4})
		image, audio := upload(png), upload(mp3)
		multi := e.ok("POST", "/api/v1/questions", teacher, obj{"type": "multiple_response", "points": 4,
			"content": `<p>pilih</p><img src="` + image + `"><audio controls src="` + audio + `"></audio><audio controls src="https://example.com/spy.mp3"></audio>`,
			"options": []obj{{"label": "A", "text": "a", "isCorrect": true}, {"label": "B", "text": "b", "isCorrect": true}, {"label": "C", "text": "c"}}})["id"].(string)
		facts := e.ok("POST", "/api/v1/questions", teacher, obj{"type": "true_false", "content": "nilai", "points": 6,
			"options": []obj{{"label": "1", "text": "s1", "isCorrect": true}, {"label": "2", "text": "s2"}, {"label": "3", "text": "s3"}}})["id"].(string)
		examID := e.ok("POST", "/api/v1/exams", teacher, obj{"title": "AKM", "duration": 60, "passing_score": 50, "show_result_after": "submit", "result_visibility": "answers",
			"questions": []obj{{"question_id": multi}, {"question_id": facts}}, "participants": []string{student, id("10231")}})["id"].(string)
		base := "/api/v1/exams/" + examID
		token := e.ok("PATCH", base+"/publish", teacher, nil)["token"]
		opt := func(text string) (id string) {
			_ = e.db.QueryRow(context.Background(), "SELECT id FROM options WHERE text = $1 AND question_id = ANY($2::uuid[])", text, []string{multi, facts}).Scan(&id)
			return
		}

		_, page := e.do("POST", base+"/start", siswa, obj{"token": token})
		for _, want := range []string{image, audio, opt("a"), opt("s3")} {
			if !strings.Contains(string(page), want) {
				t.Errorf("start misses %s", want)
			}
		}
		if s := string(page); strings.Contains(s, "example.com") || strings.Contains(s, "orrect") {
			t.Errorf("start leaks: %s", s)
		}
		// one of two keys = 2 of 4; two of three statements = 4 of 6
		e.ok("POST", base+"/submit", siswa, obj{"detailed_answers": obj{
			multi: obj{"answer": `["` + opt("a") + `"]`}, facts: obj{"answer": `{"` + opt("s1") + `":true,"` + opt("s2") + `":false,"` + opt("s3") + `":true}`}}})
		subs := e.list("GET", base+"/submissions", teacher, nil)
		if len(subs) != 2 || subs[0]["total_score"] != 60.0 || subs[1]["class_name"] != "8 A" {
			t.Errorf("submissions: %v", subs)
		}
		if _, b := e.do("GET", base+"/result", siswa, nil); strings.Contains(string(b), `"is_correct":true`) {
			t.Errorf("answers-only review leaks the key: %s", b)
		}

		e.expect(404, "GET", base+"/analysis", other, nil)
		e.expect(403, "GET", base+"/analysis", siswa, nil)
		report := e.ok("GET", base+"/analysis", teacher, nil)
		items := report["items"].([]any)
		first := items[0].(obj)
		if report["students"] != 1.0 || first["difficulty"] != 0.5 || first["options"].([]any)[0].(obj)["picked"] != 1.0 {
			t.Errorf("analysis: %v", report)
		}
	})

	t.Run("extra time, progress and announcements", func(t *testing.T) {
		e.t = t
		x := e.makeExam(teacher, nil)
		base := "/api/v1/exams/" + x.id
		e.ok("POST", base+"/start", siswa, obj{"token": "ABC123"})
		sc, tc := e.dial(siswa, x.id), e.dial(teacher, "")
		defer sc.Close()
		defer tc.Close()
		if left := waitFor(t, sc, "time_sync")["remaining_sec"].(float64); left < 3590 || left > 3600 {
			t.Errorf("remaining on connect: %v", left)
		}
		send(t, sc, "sync_answer", obj{"q_id": x.mc, "answer": `"` + x.correctOption + `"`})
		if got := waitFor(t, tc, "student_progress"); got["answered"] != 1.0 {
			t.Errorf("progress: %v", got)
		}
		send(t, sc, "sync_answer", obj{"q_id": x.short, "answer": `""`, "flagged": true})
		if got := waitFor(t, tc, "student_progress"); got["answered"] != 1.0 {
			t.Errorf("a doubt flag is not an answer: %v", got)
		}

		e.expect(404, "POST", base+"/extra-time", other, obj{"minutes": 10})
		e.expect(403, "POST", base+"/extra-time", siswa, obj{"minutes": 10})
		e.expect(400, "POST", base+"/extra-time", teacher, obj{"minutes": 0})
		// The window closed 5 minutes ago; 10 extra minutes keep this student working.
		e.sql("UPDATE exams SET end_time = NOW() - INTERVAL '5 minutes' WHERE id = $1", x.id)
		e.ok("POST", base+"/extra-time", teacher, obj{"minutes": 10, "user_ids": []string{student}})
		if got := waitFor(t, sc, "time_sync"); got["added_minutes"] != 10.0 || got["remaining_sec"].(float64) > 300 {
			t.Errorf("time_sync: %v", got)
		}
		e.hub.FinalizeExpired()
		send(t, sc, "sync_answer", obj{"q_id": x.match, "answer": `{"L1":"R1"}`})
		if ack := waitFor(t, sc, "answer_ack"); ack["saved"] != true {
			t.Errorf("answer refused inside extra time: %v", ack)
		}
		if left := e.ok("POST", base+"/start", siswa, nil)["duration_sec"].(float64); left < 280 || left > 300 {
			t.Errorf("resume gives %v seconds", left)
		}
		row := e.list("GET", "/api/v1/exams/proctor/active", teacher, nil)[0]
		if row["answered"] != 2.0 || row["total"] != 4.0 || row["extra_minutes"] != 10.0 || row["deadline"] == nil {
			t.Errorf("active: %v", row)
		}

		e.expect(404, "POST", base+"/announce", other, obj{"message": "halo"})
		if n := e.ok("POST", base+"/announce", teacher, obj{"message": " Soal 3 diralat "})["reached"]; n != 1.0 {
			t.Errorf("reached %v", n)
		}
		if got := waitFor(t, sc, "announcement"); got["message"] != "Soal 3 diralat" {
			t.Errorf("announcement: %v", got)
		}

		// Out of time: a reopened attempt must be usable, not closed again at once.
		e.sql("UPDATE exam_participants SET extra_minutes = 0 WHERE exam_id = $1", x.id)
		e.hub.FinalizeExpired()
		e.expect(409, "POST", base+"/extra-time", teacher, obj{"minutes": 5})
		e.ok("POST", base+"/participants/"+student+"/reopen", teacher, obj{"minutes": 15})
		if left := e.ok("POST", base+"/start", siswa, nil)["duration_sec"].(float64); left < 890 || left > 960 {
			t.Errorf("reopened with %v seconds", left)
		}
	})

	t.Run("participants CSV accepts NIS and semicolons", func(t *testing.T) {
		e.t = t
		draft := e.ok("POST", "/api/v1/exams", teacher, obj{"title": "Draf", "duration": 10})["id"].(string)
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		part, _ := form.CreateFormFile("file", "peserta.csv")
		_, _ = part.Write([]byte("nama;nis\nAni;10231\nBudi;10232;8 A\nAni lagi;10231\nHantu;99999\n"))
		form.Close()
		res, b := e.raw("PATCH", "/api/v1/exams/"+draft+"/import-csv", teacher, body.Bytes(), "Content-Type", form.FormDataContentType())
		var out struct {
			Success              []obj
			Not_found, Duplicate []string
		}
		if err := json.Unmarshal(b, &out); err != nil || res.StatusCode != 200 || len(out.Success) != 2 || len(out.Not_found) != 1 || len(out.Duplicate) != 1 {
			t.Errorf("import: %d %s", res.StatusCode, b)
		}
	})
}
