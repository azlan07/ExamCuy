package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"exam-backend/internal/config"
	"exam-backend/internal/database"
	"exam-backend/internal/handler"
	"exam-backend/internal/server"
	"exam-backend/internal/ws"

	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
)

type env struct {
	t   *testing.T
	db  *pgxpool.Pool
	url string
	hub *ws.Hub
}

type obj = map[string]any

// setup needs an empty database: TEST_DATABASE_URL=postgres://... go test ./...
func setup(t *testing.T) *env {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := database.NewPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		t.Fatal(err)
	}
	db.Reset()
	if err := database.RunMigrations(ctx, db, "../../sql/migrations"); err != nil {
		t.Fatalf("fresh install: %v", err)
	}
	if err := database.RunMigrations(ctx, db, "../../sql/migrations"); err != nil {
		t.Fatalf("second run: %v", err)
	}
	if err := handler.SeedUsers(db); err != nil {
		t.Fatal(err)
	}
	if err := handler.BootstrapAdmin(ctx, db, "admin@test.local", "password123"); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{JWTSecret: "test-secret-0123456789", UploadDir: t.TempDir(), CORSOrigins: []string{"http://localhost:5173"}}
	e, hub := server.New(cfg, db)
	ts := httptest.NewServer(e)
	t.Cleanup(func() { ts.Close(); db.Close() })
	return &env{t: t, db: db, url: ts.URL, hub: hub}
}

func (e *env) do(method, path, token string, body any, headers ...string) (int, []byte) {
	e.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.url+path, r)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, b
}

func (e *env) ok(method, path, token string, body any) obj {
	e.t.Helper()
	code, b := e.do(method, path, token, body)
	if code >= 300 {
		e.t.Fatalf("%s %s: %d %s", method, path, code, b)
	}
	var out obj
	_ = json.Unmarshal(b, &out)
	return out
}

func (e *env) expect(want int, method, path, token string, body any) {
	e.t.Helper()
	if code, b := e.do(method, path, token, body); code != want {
		e.t.Errorf("%s %s: got %d want %d: %s", method, path, code, want, b)
	}
}

func (e *env) login(email, password string) (string, string) {
	out := e.ok("POST", "/api/v1/auth/login", "", obj{"email": email, "password": password})
	return out["token"].(string), out["refresh_token"].(string)
}

func (e *env) sql(q string, args ...any) {
	e.t.Helper()
	if _, err := e.db.Exec(context.Background(), q, args...); err != nil {
		e.t.Fatal(err)
	}
}

const student = "d3b07384-d113-4ec5-a55d-e0c159828551"

type exam struct {
	id                      string
	mc, short, match, essay string
	correctOption           string
}

func (e *env) makeExam(teacher string, extra obj) exam {
	e.t.Helper()
	q := func(body obj) string { return e.ok("POST", "/api/v1/questions", teacher, body)["id"].(string) }
	x := exam{
		mc: q(obj{"type": "multiple_choice", "content": "<p>mc</p>", "points": 2, "explanation": "karena", "options": []obj{
			{"label": "A", "text": `<img src=x onerror="alert(1)">benar`, "isCorrect": true}, {"label": "B", "text": "x < 5 & y", "isCorrect": false}}}),
		short: q(obj{"type": "short_answer", "content": "short", "points": 2, "options": []obj{{"label": "KEY", "text": "Tom's Key", "isCorrect": true}}}),
		match: q(obj{"type": "matching", "content": "match", "points": 4, "pairs": []obj{{"leftText": "L1", "rightText": "R1"}, {"leftText": "L2", "rightText": "R2"}}}),
		essay: q(obj{"type": "essay", "content": "essay", "points": 2}),
	}
	body := obj{"title": "UTS", "duration": 60, "passing_score": 70, "max_grade": 100, "token": "ABC123",
		"show_result_after": "submit", "result_visibility": "full_review", "show_explanation": true,
		"questions":    []obj{{"question_id": x.mc}, {"question_id": x.short}, {"question_id": x.match}, {"question_id": x.essay}},
		"participants": []string{student}}
	for k, v := range extra {
		body[k] = v
	}
	x.id = e.ok("POST", "/api/v1/exams", teacher, body)["id"].(string)
	e.ok("PATCH", "/api/v1/exams/"+x.id+"/publish", teacher, nil)
	if err := e.db.QueryRow(context.Background(), "SELECT id FROM options WHERE question_id = $1 AND is_correct", x.mc).Scan(&x.correctOption); err != nil {
		e.t.Fatal(err)
	}
	return x
}

func (x exam) answers() obj {
	return obj{
		x.mc:    obj{"answer": `"` + x.correctOption + `"`},
		x.short: obj{"answer": "  tom's key "}, // not JSON on purpose
		x.match: obj{"answer": `{"L1":"R1","L2":"R2"}`},
		x.essay: obj{"answer": `"uraian"`},
	}
}

func TestFlow(t *testing.T) {
	e := setup(t)
	teacher, teacherRefresh := e.login("teacher@cuyexam.test", "password")
	siswa, siswaRefresh := e.login("siswa@cuyexam.test", "password")
	admin, _ := e.login("admin@test.local", "password123") // AUD-028
	x := e.makeExam(teacher, nil)
	base := "/api/v1/exams/" + x.id

	t.Run("AUD-003 students cannot reach staff routes", func(t *testing.T) {
		e.t = t
		for _, r := range [][2]string{{"GET", "/api/v1/questions"}, {"GET", "/api/v1/students"}, {"GET", "/api/v1/question-categories"},
			{"POST", "/api/v1/exams"}, {"DELETE", base}, {"PATCH", base + "/unpublish"}, {"POST", base + "/regenerate-token"},
			{"GET", "/api/v1/exams/grading/essays"}, {"POST", "/api/v1/exams/grading/submit"}, {"PATCH", base + "/publish-results"},
			{"GET", base + "/submissions"}, {"GET", "/api/v1/users"}} {
			e.expect(403, r[0], r[1], siswa, obj{})
		}
		e.expect(200, "GET", "/api/v1/users", admin, nil)
	})

	t.Run("AUD-013 no token or participant list for students", func(t *testing.T) {
		e.t = t
		for _, p := range []string{"/api/v1/exams", base} {
			_, b := e.do("GET", p, siswa, nil)
			for _, leak := range []string{"ABC123", student, x.mc} {
				if strings.Contains(string(b), leak) {
					t.Errorf("%s leaks %s: %s", p, leak, b)
				}
			}
		}
	})

	t.Run("AUD-009 submit before start, wrong token, not yet open", func(t *testing.T) {
		e.t = t
		e.expect(403, "POST", base+"/submit", siswa, obj{"detailed_answers": x.answers()})
		e.expect(401, "POST", base+"/start", siswa, obj{"token": "NOPE00"})
		later := e.makeExam(teacher, obj{"start_time": time.Now().Add(time.Hour), "end_time": time.Now().Add(2 * time.Hour)})
		e.expect(403, "POST", "/api/v1/exams/"+later.id+"/start", siswa, obj{"token": "ABC123"})
	})

	var rights []any
	t.Run("AUD-010 and AUD-008 start hides keys and scripts", func(t *testing.T) {
		e.t = t
		code, b := e.do("POST", base+"/start", siswa, obj{"token": "abc123"})
		if code != 200 {
			t.Fatalf("start %d %s", code, b)
		}
		for _, leak := range []string{"onerror", "Tom's Key", "Tom\\u0027s Key", "ABC123", "is_correct", "karena"} {
			if strings.Contains(string(b), leak) {
				t.Errorf("start leaks %q", leak)
			}
		}
		var out obj
		_ = json.Unmarshal(b, &out)
		for _, q := range out["questions"].([]any) {
			for _, m := range q.(obj)["match_pairs"].([]any) {
				rights = append(rights, m.(obj)["right_text"])
			}
		}
		if len(rights) != 2 {
			t.Errorf("rights %v", rights)
		}
	})

	t.Run("AUD-005 resume returns saved answers", func(t *testing.T) {
		e.t = t
		conn := e.dial(siswa, x.id)
		defer conn.Close()
		send(t, conn, "sync_answer", obj{"q_id": x.essay, "answer": `"uraian"`, "time_spent_seconds": 3})
		if ack := waitFor(t, conn, "answer_ack"); ack["saved"] != true { // AUD-026
			t.Errorf("ack %v", ack)
		}
		out := e.ok("POST", base+"/start", siswa, obj{})
		if a := out["answers"].(obj)[x.essay].(obj)["answer"]; a != `"uraian"` {
			t.Errorf("resume answer %v", a)
		}
	})

	t.Run("AUD-004 AUD-012 grading and scale", func(t *testing.T) {
		e.t = t
		e.ok("POST", base+"/submit", siswa, obj{"detailed_answers": x.answers()})
		r := e.ok("GET", base+"/result", siswa, nil)["result"].(obj)
		if r["total_score"] != 80.0 || r["percentage"] != 80.0 || r["is_passed"] != true {
			t.Errorf("objective only: %v", r)
		}
		_, b := e.do("GET", "/api/v1/exams/grading/essays?exam_id="+x.id, teacher, nil)
		for _, want := range []string{`"answer_id":`, `"answer_text":"uraian"`, `"current_score":null`} {
			if !strings.Contains(string(b), want) {
				t.Errorf("essay queue missing %s: %s", want, b)
			}
		}
		var essayID string
		_ = e.db.QueryRow(context.Background(), "SELECT id FROM student_answers WHERE exam_id=$1 AND question_id=$2", x.id, x.essay).Scan(&essayID)
		out := e.ok("POST", "/api/v1/exams/grading/submit", teacher, obj{"answer_id": essayID, "score": 2})
		if out["total_score"] != 100.0 {
			t.Errorf("with essay: %v", out)
		}
	})

	t.Run("teacher override of an auto-graded short answer survives regrading", func(t *testing.T) {
		e.t = t
		var shortID string
		_ = e.db.QueryRow(context.Background(), "SELECT id FROM student_answers WHERE exam_id=$1 AND question_id=$2", x.id, x.short).Scan(&shortID)
		for score, total := range map[int]float64{1: 90, 2: 100} {
			out := e.ok("POST", "/api/v1/exams/grading/submit", teacher, obj{"answer_id": shortID, "score": score})
			if out["total_score"] != total {
				t.Errorf("score %d: %v", score, out)
			}
		}
	})

	t.Run("AUD-009 resubmit cannot overwrite graded answers", func(t *testing.T) {
		e.t = t
		e.ok("POST", base+"/submit", siswa, obj{"detailed_answers": obj{x.essay: obj{"answer": `"diganti"`}}})
		var data string
		_ = e.db.QueryRow(context.Background(), "SELECT answer_data::text FROM student_answers WHERE exam_id=$1 AND question_id=$2", x.id, x.essay).Scan(&data)
		if data != `"uraian"` {
			t.Errorf("answer changed: %s", data)
		}
	})

	t.Run("AUD-011 review keeps real pairs, explanation saved", func(t *testing.T) {
		e.t = t
		_, b := e.do("GET", base+"/result", siswa, nil)
		for _, want := range []string{`"left_text":"L1","right_text":"R1"`, `"left_text":"L2","right_text":"R2"`, "karena"} {
			if !strings.Contains(string(b), want) {
				t.Errorf("review missing %s: %s", want, b)
			}
		}
	})

	t.Run("AUD-016 retake up to the limit, AUD-007 deadline finalizes and grades", func(t *testing.T) {
		e.t = t
		y := e.makeExam(teacher, obj{"max_attempts": 2})
		p := "/api/v1/exams/" + y.id
		e.ok("POST", p+"/start", siswa, obj{"token": "ABC123"})
		e.ok("POST", p+"/submit", siswa, obj{"detailed_answers": y.answers()})
		e.ok("POST", p+"/start", siswa, obj{"token": "ABC123"})

		// a silent connection alone must not end the exam
		e.sql("UPDATE exam_participants SET last_heartbeat_at = NOW() - INTERVAL '30 minutes' WHERE exam_id = $1", y.id)
		e.hub.FinalizeExpired()
		status := func() (s string) {
			_ = e.db.QueryRow(context.Background(), "SELECT status FROM exam_participants WHERE exam_id=$1", y.id).Scan(&s)
			return
		}
		if status() != "started" {
			t.Fatalf("heartbeat ended the exam: %s", status())
		}
		conn := e.dial(siswa, y.id)
		defer conn.Close()
		send(t, conn, "sync_answer", obj{"q_id": y.mc, "answer": `"` + y.correctOption + `"`})
		waitFor(t, conn, "answer_ack")
		e.sql("UPDATE exam_participants SET started_at = NOW() - INTERVAL '2 hours' WHERE exam_id = $1", y.id)
		send(t, conn, "sync_answer", obj{"q_id": y.short, "answer": "Tom's Key"})
		if ack := waitFor(t, conn, "answer_ack"); ack["saved"] != false {
			t.Errorf("late autosave accepted: %v", ack)
		}
		e.hub.FinalizeExpired()
		var score int
		_ = e.db.QueryRow(context.Background(), "SELECT total_score FROM exam_results WHERE exam_id=$1", y.id).Scan(&score)
		if status() != "submitted" || score != 20 {
			t.Errorf("after deadline: status=%s score=%d", status(), score)
		}
		e.expect(403, "POST", p+"/start", siswa, obj{"token": "ABC123"})
	})

	t.Run("AUD-014 force submit from the proctor dashboard", func(t *testing.T) {
		e.t = t
		y := e.makeExam(teacher, nil)
		e.ok("POST", "/api/v1/exams/"+y.id+"/start", siswa, obj{"token": "ABC123"})
		sc := e.dial(siswa, y.id)
		defer sc.Close()
		tc := e.dial(teacher, "")
		defer tc.Close()
		send(t, tc, "force_submit", obj{"target_user_id": student, "exam_id": y.id})
		waitFor(t, sc, "force_submit")
		if ack := waitFor(t, tc, "force_submit_ack"); ack["ok"] != true {
			t.Errorf("ack %v", ack)
		}
	})

	t.Run("AUD-015 one message per frame under burst", func(t *testing.T) {
		e.t = t
		tc := e.dial(teacher, "")
		defer tc.Close()
		sc := e.dial(siswa, x.id)
		defer sc.Close()
		for i := 0; i < 100; i++ {
			send(t, sc, "heartbeat", obj{})
		}
		_ = tc.SetReadDeadline(time.Now().Add(5 * time.Second))
		for i := 0; i < 100; i++ {
			_, data, err := tc.ReadMessage()
			if err != nil {
				t.Fatalf("after %d: %v", i, err)
			}
			if !json.Valid(data) {
				t.Fatalf("frame %d holds more than one message: %s", i, data)
			}
		}
	})

	t.Run("AUD-025 published exam edits", func(t *testing.T) {
		e.t = t
		body := obj{"title": "UTS", "duration": 60, "token": "ABC123", "questions": []obj{{"question_id": x.mc}}, "participants": []string{student}}
		e.expect(409, "PUT", base, teacher, body)
		body["questions"] = []obj{{"question_id": x.mc}, {"question_id": x.short}, {"question_id": x.match}, {"question_id": x.essay}}
		e.expect(200, "PUT", base, teacher, body)
		body["participants"] = []string{}
		e.expect(409, "PUT", base, teacher, body)
	})

	t.Run("AUD-024 validation and no database errors leaked", func(t *testing.T) {
		e.t = t
		e.expect(400, "POST", "/api/v1/exams", teacher, obj{"title": "", "duration": -5})
		e.expect(400, "POST", "/api/v1/users", admin, obj{"email": "a@b.co", "name": "", "password": "", "role": "student"})
		e.expect(409, "POST", "/api/v1/users", admin, obj{"email": "siswa@cuyexam.test", "name": "x", "password": "password123", "role": "student"})
		e.expect(400, "GET", "/api/v1/exams/not-a-uuid", teacher, nil)
		e.expect(400, "POST", "/api/v1/questions", teacher, obj{"type": "multiple_choice", "content": "x", "points": 1})
		// update path used to re-read a consumed body
		e.expect(200, "POST", "/api/v1/question-categories", teacher, obj{"name": "Kimia"})
		qid := e.ok("POST", "/api/v1/questions", teacher, obj{"type": "essay", "content": "a", "points": 1})["id"].(string)
		e.expect(200, "PUT", "/api/v1/questions/"+qid, teacher, obj{"type": "essay", "content": "b", "points": 2})
		e.expect(200, "GET", "/api/v1/questions", teacher, nil)
	})

	t.Run("AUD-023 query token only for websocket", func(t *testing.T) {
		e.t = t
		e.expect(401, "GET", "/api/v1/exams?token="+siswa, "", nil)
		h := http.Header{"Origin": {"http://evil.example"}}
		if _, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(e.url, "http")+"/api/v1/ws?token="+siswa, h); err == nil {
			t.Error("foreign origin accepted")
		}
	})

	t.Run("AUD-020 spoofed forwarded header does not reset the limit", func(t *testing.T) {
		e.t = t
		last := 0
		for i := 0; i < 15; i++ {
			last, _ = e.do("POST", "/api/v1/auth/login", "", obj{"email": "victim@x.co", "password": "bad"}, "X-Forwarded-For", "10.0.0."+string(rune('0'+i%10)))
		}
		if last != 429 {
			t.Errorf("got %d", last)
		}
		e.login("admin@test.local", "password123") // other accounts on the same IP still work
	})

	t.Run("AUD-019 token types, demotion, logout", func(t *testing.T) {
		e.t = t
		e.expect(401, "GET", "/api/v1/exams", siswaRefresh, nil)
		e.expect(401, "POST", "/api/v1/auth/refresh", "", obj{"refresh_token": siswa})
		e.expect(200, "POST", "/api/v1/auth/refresh", "", obj{"refresh_token": siswaRefresh})
		e.ok("PUT", "/api/v1/users/d3b07384-d113-4ec5-a55d-e0c159828552", admin, obj{"email": "teacher@cuyexam.test", "name": "T", "role": "student"})
		e.expect(401, "GET", "/api/v1/questions", teacher, nil)
		e.expect(401, "POST", "/api/v1/auth/refresh", "", obj{"refresh_token": teacherRefresh})
		e.ok("POST", "/api/v1/auth/logout", siswa, nil)
		e.expect(401, "GET", "/api/v1/exams", siswa, nil)
		e.expect(401, "POST", "/api/v1/auth/refresh", "", obj{"refresh_token": siswaRefresh})
	})
}

func (e *env) dial(token, examID string) *websocket.Conn {
	e.t.Helper()
	u := "ws" + strings.TrimPrefix(e.url, "http") + "/api/v1/ws?token=" + token
	if examID != "" {
		u += "&exam_id=" + examID
	}
	conn, _, err := websocket.DefaultDialer.Dial(u, nil)
	if err != nil {
		e.t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond) // registration happens after the upgrade
	return conn
}

func send(t *testing.T, c *websocket.Conn, kind string, payload any) {
	t.Helper()
	if err := c.WriteJSON(obj{"type": kind, "payload": payload}); err != nil {
		t.Fatal(err)
	}
}

func waitFor(t *testing.T, c *websocket.Conn, kind string) obj {
	t.Helper()
	_ = c.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		var m struct {
			Type    string `json:"type"`
			Payload obj    `json:"payload"`
		}
		if err := c.ReadJSON(&m); err != nil {
			t.Fatalf("waiting for %s: %v", kind, err)
		}
		if m.Type == kind {
			return m.Payload
		}
	}
}

func TestLockdownOwnershipImport(t *testing.T) {
	e := setup(t)
	teacher, _ := e.login("teacher@cuyexam.test", "password")
	siswa, _ := e.login("siswa@cuyexam.test", "password")
	admin, _ := e.login("admin@test.local", "password123")
	e.ok("POST", "/api/v1/users", admin, obj{"email": "guru2@test.local", "name": "Guru Dua", "role": "teacher", "password": "password123"})
	other, _ := e.login("guru2@test.local", "password123")

	x := e.makeExam(teacher, obj{"lockdown": true, "max_attempts": 3})
	base := "/api/v1/exams/" + x.id
	report := func(id, kind string) obj {
		return e.ok("POST", base+"/violation", siswa, obj{"id": id, "type": kind})
	}
	row := func() (status string, count int, cheated bool) {
		_ = e.db.QueryRow(context.Background(), "SELECT status, cheat_count, cheated FROM exam_participants WHERE exam_id=$1", x.id).Scan(&status, &count, &cheated)
		return
	}

	e.ok("POST", base+"/start", siswa, obj{"token": "ABC123"})
	tc := e.dial(teacher, "")
	defer tc.Close()
	report("a", "tab_hidden")
	if w := waitFor(t, tc, "cheat_warning"); w["count"] != 1.0 {
		t.Errorf("warning %v", w)
	}
	report("a", "tab_hidden") // retry of the same report
	report("p", "clipboard_paste")
	for _, kind := range []string{"fullscreen_unavailable", "devtools_open", "screenshot", "multi_screen"} {
		report(kind, kind) // logged, never a strike
	}
	report("b", "still_away")
	if _, n, c := row(); n != 2 || c {
		t.Fatalf("after two strikes: %d %v", n, c)
	}
	if out := report("c", "fullscreen_exit"); out["terminated"] != true {
		t.Errorf("third strike: %v", out)
	}
	if s, n, c := row(); s != "submitted" || n != 3 || !c {
		t.Errorf("terminated: %s %d %v", s, n, c)
	}
	e.expect(403, "POST", base+"/start", siswa, obj{"token": "ABC123"}) // attempts remain, still barred

	reopen := base + "/participants/" + student + "/reopen"
	e.expect(403, "POST", reopen, siswa, nil)
	e.expect(404, "POST", reopen, other, nil)
	e.ok("POST", reopen, teacher, nil)
	if s, n, c := row(); s != "started" || n != 0 || c {
		t.Errorf("reopened: %s %d %v", s, n, c)
	}

	t.Run("a second device replaces the first and alerts the teacher", func(t *testing.T) {
		e.t = t
		first := e.dial(siswa, x.id+"&device=lab-1")
		defer first.Close()
		send(t, first, "ping", nil)
		waitFor(t, first, "pong")
		second := e.dial(siswa, x.id+"&device=hp-1")
		defer second.Close()
		waitFor(t, first, "session_replaced")
		for w := (obj{}); w["kind"] != "multi_device"; {
			w = waitFor(t, tc, "cheat_warning")
		}
		send(t, second, "ping", nil)
		waitFor(t, second, "pong")
		same := e.dial(siswa, x.id+"&device=hp-1") // a reconnect of the same device replaces nobody
		defer same.Close()
		send(t, second, "ping", nil)
		waitFor(t, second, "pong")
		var logged int
		_ = e.db.QueryRow(context.Background(), "SELECT count(*) FROM audit_logs WHERE exam_id=$1 AND event_type='multi_device'", x.id).Scan(&logged)
		if _, n, _ := row(); logged != 1 || n != 0 {
			t.Errorf("logged %d times, %d strikes", logged, n)
		}
	})

	// without lockdown, strikes are counted but never end the exam
	y := e.makeExam(teacher, nil)
	e.ok("POST", "/api/v1/exams/"+y.id+"/start", siswa, obj{"token": "ABC123"})
	for _, id := range []string{"1", "2", "3", "4"} {
		if out := e.ok("POST", "/api/v1/exams/"+y.id+"/violation", siswa, obj{"id": id, "type": "tab_hidden"}); out["terminated"] != false {
			t.Errorf("terminated without lockdown: %v", out)
		}
	}

	t.Run("teachers cannot touch each other's data", func(t *testing.T) {
		e.t = t
		for _, r := range [][2]string{{"PUT", base}, {"DELETE", base}, {"GET", base}, {"GET", base + "/submissions"}, {"PATCH", base + "/publish-results"},
			{"POST", base + "/regrade"}, {"PUT", "/api/v1/questions/" + x.mc}, {"DELETE", "/api/v1/questions/" + x.mc}} {
			e.expect(404, r[0], r[1], other, obj{})
		}
		e.expect(403, "POST", "/api/v1/exams", other, obj{"title": "curi", "duration": 10, "questions": []obj{{"question_id": x.mc}}})
		for _, p := range []string{"/api/v1/exams", "/api/v1/questions", "/api/v1/exams/proctor/active", "/api/v1/exams/proctor/audit-logs", "/api/v1/exams/grading/essays"} {
			if _, b := e.do("GET", p, other, nil); strings.TrimSpace(string(b)) != "[]" {
				t.Errorf("%s: %s", p, b)
			}
		}
		e.ok("GET", base+"/submissions", admin, nil)
	})

	t.Run("regrade repairs scores and keeps the teacher's", func(t *testing.T) {
		e.t = t
		e.ok("POST", base+"/submit", siswa, obj{"detailed_answers": x.answers()})
		var essay string
		_ = e.db.QueryRow(context.Background(), "SELECT id FROM student_answers WHERE exam_id=$1 AND question_id=$2", x.id, x.essay).Scan(&essay)
		e.ok("POST", "/api/v1/exams/grading/submit", teacher, obj{"answer_id": essay, "score": 1})
		e.sql("UPDATE student_answers SET score = 0 WHERE exam_id = $1 AND NOT manual", x.id) // damaged old data
		e.sql("UPDATE exam_results SET total_score = 0 WHERE exam_id = $1", x.id)
		e.ok("POST", base+"/regrade", teacher, nil)
		var total int
		_ = e.db.QueryRow(context.Background(), "SELECT total_score FROM exam_results WHERE exam_id=$1", x.id).Scan(&total)
		if total != 90 {
			t.Errorf("regraded total %d", total)
		}
	})

	t.Run("bulk import reports bad rows", func(t *testing.T) {
		e.t = t
		e.expect(403, "POST", "/api/v1/users/import", teacher, obj{"users": []obj{}})
		out := e.ok("POST", "/api/v1/users/import", admin, obj{"users": []obj{
			{"name": "Ani", "email": "Ani@test.local", "password": "password123"},
			{"name": "Budi", "email": "ani@test.local", "password": "password123"},
			{"name": "", "email": "c@test.local", "password": "password123"},
			{"name": "Dedi", "email": "d@test.local", "password": "pendek"},
		}})
		if out["created"] != 1.0 || len(out["failed"].([]any)) != 3 {
			t.Errorf("import: %v", out)
		}
		e.login("ani@test.local", "password123")
	})
}
