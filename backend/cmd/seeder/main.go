package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://exam:exam_secret@localhost:1234/exam_db?sslmode=disable"
	}
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer pool.Close()

	var userID string
	err = pool.QueryRow(ctx, "SELECT id FROM users WHERE role <> 'student' LIMIT 1").Scan(&userID)
	if err != nil {
		log.Fatalf("no staff account yet; start the server once with ADMIN_EMAIL/ADMIN_PASSWORD: %v", err)
	}

	log.Println("Cleaning up existing dummy data...")
	_, _ = pool.Exec(ctx, "DELETE FROM question_bank WHERE 'dummy' = ANY(tags)")
	_, _ = pool.Exec(ctx, "DELETE FROM question_categories WHERE name IN ('Matematika Dasar', 'Fisika Terapan', 'Biologi Sel')")

	subjects := []string{"Matematika Dasar", "Fisika Terapan", "Biologi Sel"}

	for i, subject := range subjects {
		log.Printf("Seeding bank %d: %s...", i+1, subject)
		tags := []string{"dummy", subject}

		var catID string
		err = pool.QueryRow(ctx, `
			INSERT INTO question_categories (name, description)
			VALUES ($1, $2)
			RETURNING id
		`, subject, "Bank Soal dummy untuk pelajaran "+subject).Scan(&catID)
		if err != nil {
			log.Fatalf("Failed to create category: %v", err)
		}

		// A. 20 Multiple Choice Questions
		for j := 1; j <= 20; j++ {
			var qID string
			title := fmt.Sprintf("[%s] Soal Objektif %d", subject, j)
			content := fmt.Sprintf("<p>Manakah dari pilihan di bawah ini yang merupakan jawaban benar untuk <b>Soal Objektif %d</b> mata pelajaran <b>%s</b>?</p>", j, subject)
			err = pool.QueryRow(ctx, `
				INSERT INTO question_bank (type, title, content, default_points, created_by, tags, category_id, is_active)
				VALUES ('multiple_choice', $1, $2, 1, $3, $4, $5, true)
				RETURNING id
			`, title, content, userID, tags, catID).Scan(&qID)
			if err != nil {
				log.Fatalf("Failed to insert objective question: %v", err)
			}

			correctIdx := rand.Intn(5)
			labels := []string{"A", "B", "C", "D", "E"}
			for k := 0; k < 5; k++ {
				isCorrect := (k == correctIdx)
				optContent := fmt.Sprintf("<p>Opsi %s</p>", labels[k])
				_, err = pool.Exec(ctx, `
					INSERT INTO options (question_id, label, text, is_correct, sort_order)
					VALUES ($1, $2, $3, $4, $5)
				`, qID, labels[k], optContent, isCorrect, k)
				if err != nil {
					log.Fatalf("Failed to insert option: %v", err)
				}
			}
		}

		// B. 5 Matching Questions
		for j := 1; j <= 5; j++ {
			var qID string
			title := fmt.Sprintf("[%s] Soal Mencocokkan %d", subject, j)
			content := fmt.Sprintf("<p>Cocokkan pasangan pernyataan di bawah ini dengan tepat untuk <b>Soal Mencocokkan %d</b> mata pelajaran <b>%s</b>.</p>", j, subject)
			err = pool.QueryRow(ctx, `
				INSERT INTO question_bank (type, title, content, default_points, created_by, tags, category_id, is_active)
				VALUES ('matching', $1, $2, 5, $3, $4, $5, true)
				RETURNING id
			`, title, content, userID, tags, catID).Scan(&qID)
			if err != nil {
				log.Fatalf("Failed to insert matching question: %v", err)
			}

			for k := 1; k <= 4; k++ {
				left := fmt.Sprintf("Premis %d", k)
				right := fmt.Sprintf("Jawaban Pasangan %d", k)
				_, err = pool.Exec(ctx, `
					INSERT INTO match_pairs (question_id, left_text, right_text, sort_order)
					VALUES ($1, $2, $3, $4)
				`, qID, left, right, k)
				if err != nil {
					log.Fatalf("Failed to insert match pair: %v", err)
				}
			}
		}

		// C. 5 Essay Questions
		for j := 1; j <= 5; j++ {
			var qID string
			title := fmt.Sprintf("[%s] Soal Essay %d", subject, j)
			content := fmt.Sprintf("<p>Jelaskan secara komprehensif jawaban Anda terkait <b>Soal Essay %d</b> mata pelajaran <b>%s</b>! (Tuliskan alasan beserta penjabarannya)</p>", j, subject)
			err = pool.QueryRow(ctx, `
				INSERT INTO question_bank (type, title, content, default_points, created_by, tags, category_id, is_active)
				VALUES ('essay', $1, $2, 10, $3, $4, $5, true)
				RETURNING id
			`, title, content, userID, tags, catID).Scan(&qID)
			if err != nil {
				log.Fatalf("Failed to insert essay question: %v", err)
			}
		}

		log.Printf("Successfully seeded %s", subject)
	}
	fmt.Println("All 3 dummy question banks seeded successfully (90 questions total)!")
}
