package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Question is something a person keeps asking themselves, with what they think now (OpenSpec change questions).
type Question struct {
	ID       int64  `json:"id"`
	Question string `json:"question"`
	// Answer is what the person thinks now: the last thought among the steps.
	Answer string `json:"answer,omitempty"`
	// Articles is how many kept articles bear on it.
	Articles  int       `json:"articles"`
	CreatedAt time.Time `json:"createdAt"`
	ChangedAt time.Time `json:"changedAt"`
}

// Step is one step of a question: a kept article that bears on it, or a thought.
type Step struct {
	ID int64 `json:"id"`
	// Kept is the article; a step without one is a thought.
	Kept *StepKept `json:"kept,omitempty"`
	// Bond is how the article bears on the question: one of Bonds, or empty when not said.
	Bond string `json:"bond,omitempty"`
	// Text is why the article does, or the thought itself.
	Text    string    `json:"text"`
	AddedBy string    `json:"addedBy,omitempty"`
	At      time.Time `json:"at"`
}

// StepKept is what a step shows of its article: the first highlight says what the person saw in it.
type StepKept struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Source   string `json:"source"`
	Category string `json:"category"`
	Quote    string `json:"quote,omitempty"`
}

// Bonds are the ways an article bears on a question.
var Bonds = []string{"supports", "deepens", "contradicts"}

// ErrQuestion says that a question or a step is not well formed, and ErrTwice that the article is already in it.
var (
	ErrQuestion = errors.New("question")
	ErrTwice    = errors.New("already in the question")
)

// MaxQuestion is the longest question, in characters.
const MaxQuestion = 200

func cleanQuestion(q string) (string, error) {
	q = strings.Join(strings.Fields(q), " ")
	if q == "" || utf8.RuneCountInString(q) > MaxQuestion {
		return "", ErrQuestion
	}
	return q, nil
}

const questionColumns = `q.id, q.question, q.created_at, q.changed_at,
	(SELECT count(*) FROM question_steps s WHERE s.question_id = q.id AND s.memory_id IS NOT NULL),
	coalesce((SELECT s.text FROM question_steps s WHERE s.question_id = q.id AND s.memory_id IS NULL
		ORDER BY s.id DESC LIMIT 1), '')`

func scanQuestion(row interface{ Scan(...any) error }) (*Question, error) {
	var q Question
	var created, changed int64
	if err := row.Scan(&q.ID, &q.Question, &created, &changed, &q.Articles, &q.Answer); errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}
	q.CreatedAt, q.ChangedAt = time.Unix(created, 0), time.Unix(changed, 0)
	return &q, nil
}

// Questions lists the questions, the last changed first.
func (s *Store) Questions(ctx context.Context) ([]Question, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT "+questionColumns+" FROM questions q ORDER BY q.changed_at DESC, q.id DESC")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := []Question{}
	for rows.Next() {
		q, err := scanQuestion(rows)
		if err != nil {
			return nil, err
		}
		all = append(all, *q)
	}
	return all, rows.Err()
}

// QuestionOne reads one question with its steps, in the order they were added.
func (s *Store) QuestionOne(ctx context.Context, id int64) (*Question, []Step, error) {
	q, err := scanQuestion(s.rd.QueryRowContext(ctx, "SELECT "+questionColumns+" FROM questions q WHERE q.id = ?", id))
	if err != nil {
		return nil, nil, err
	}
	rows, err := s.rd.QueryContext(ctx, `SELECT s.id, s.bond, s.text, s.added_by, s.created_at, m.id, m.title, m.source,
		m.category, coalesce((SELECT k.quote FROM marks k WHERE k.memory_id = m.id ORDER BY k.at, k.id LIMIT 1), '')
		FROM question_steps s LEFT JOIN memory m ON m.id = s.memory_id WHERE s.question_id = ? ORDER BY s.id`, id)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()
	steps := []Step{}
	for rows.Next() {
		var st Step
		var at int64
		var kept sql.NullInt64
		var title, source, category sql.NullString
		var quote string
		if err := rows.Scan(&st.ID, &st.Bond, &st.Text, &st.AddedBy, &at, &kept, &title, &source, &category, &quote); err != nil {
			return nil, nil, err
		}
		st.At = time.Unix(at, 0)
		if kept.Valid {
			st.Kept = &StepKept{ID: kept.Int64, Title: title.String, Source: source.String, Category: category.String, Quote: quote}
		}
		steps = append(steps, st)
	}
	return q, steps, rows.Err()
}

// QuestionArticles are the kept things in each question, by question.
func (s *Store) QuestionArticles(ctx context.Context) (map[int64][]int64, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT question_id, memory_id FROM question_steps WHERE memory_id IS NOT NULL ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := map[int64][]int64{}
	for rows.Next() {
		var q, k int64
		if err := rows.Scan(&q, &k); err != nil {
			return nil, err
		}
		all[q] = append(all[q], k)
	}
	return all, rows.Err()
}

// AddQuestion opens a question, with what the person thinks of it so far, when they say.
func (s *Store) AddQuestion(ctx context.Context, question, answer, by string, now time.Time) (int64, error) {
	question, err := cleanQuestion(question)
	if err != nil {
		return 0, err
	}
	answer = strings.TrimSpace(answer)
	if len(answer) > MaxNote {
		return 0, ErrQuestion
	}
	var id int64
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "INSERT INTO questions (question, created_at, changed_at) VALUES (?, ?, ?)", question, now.Unix(), now.Unix())
		if err != nil {
			return err
		}
		if id, err = res.LastInsertId(); err != nil || answer == "" {
			return err
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO question_steps (question_id, text, added_by, created_at) VALUES (?, ?, ?, ?)", id, answer, by, now.Unix())
		return err
	})
	return id, err
}

// ChangeQuestion rewords a question.
func (s *Store) ChangeQuestion(ctx context.Context, id int64, question string, now time.Time) error {
	question, err := cleanQuestion(question)
	if err != nil {
		return err
	}
	return s.one(ctx, "UPDATE questions SET question = ?, changed_at = ? WHERE id = ?", question, now.Unix(), id)
}

// RemoveQuestion removes a question with its steps; what was kept stays.
func (s *Store) RemoveQuestion(ctx context.Context, id int64) error {
	return s.one(ctx, "DELETE FROM questions WHERE id = ?", id)
}

// one runs a change to one row, which must be there.
func (s *Store) one(ctx context.Context, query string, args ...any) error {
	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func checkStep(article bool, bond, text string) error {
	if len(text) > MaxNote || (!article && (text == "" || bond != "")) || (bond != "" && !slices.Contains(Bonds, bond)) {
		return ErrQuestion
	}
	return nil
}

// AddStep adds a step at the end of a question: a kept article (keptID) with how it bears on it and why, or, with
// keptID 0, a thought, which becomes the answer.
func (s *Store) AddStep(ctx context.Context, questionID, keptID int64, bond, text, by string, now time.Time) error {
	text = strings.TrimSpace(text)
	if err := checkStep(keptID != 0, bond, text); err != nil {
		return err
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		var there, kept, twice bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM questions WHERE id = ?),
			? = 0 OR EXISTS (SELECT 1 FROM memory WHERE id = ?),
			EXISTS (SELECT 1 FROM question_steps WHERE question_id = ? AND memory_id = ?)`,
			questionID, keptID, keptID, questionID, keptID).Scan(&there, &kept, &twice); err != nil {
			return err
		}
		switch {
		case !there || !kept:
			return ErrNotFound
		case twice:
			return ErrTwice
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO question_steps (question_id, memory_id, bond, text, added_by, created_at)
			VALUES (?, nullif(?, 0), ?, ?, ?, ?)`, questionID, keptID, bond, text, by, now.Unix()); err != nil {
			return err
		}
		return touchQuestion(ctx, tx, questionID, now)
	})
}

func touchQuestion(ctx context.Context, tx *sql.Tx, id int64, now time.Time) error {
	_, err := tx.ExecContext(ctx, "UPDATE questions SET changed_at = ? WHERE id = ?", now.Unix(), id)
	return err
}

// ChangeStep changes how an article bears on its question, or a step's text; nil leaves that one as it is. by is who
// changes it: what the person changes is theirs from then on.
func (s *Store) ChangeStep(ctx context.Context, id int64, bond, text *string, by string, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		var question int64
		var article bool
		var oldBond, oldText string
		err := tx.QueryRowContext(ctx, "SELECT question_id, memory_id IS NOT NULL, bond, text FROM question_steps WHERE id = ?", id).
			Scan(&question, &article, &oldBond, &oldText)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if bond != nil {
			oldBond = *bond
		}
		if text != nil {
			oldText = strings.TrimSpace(*text)
		}
		if err := checkStep(article, oldBond, oldText); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE question_steps SET bond = ?, text = ?, added_by = ? WHERE id = ?", oldBond, oldText, by, id); err != nil {
			return err
		}
		return touchQuestion(ctx, tx, question, now)
	})
}

// RemoveStep takes a step out of its question.
func (s *Store) RemoveStep(ctx context.Context, id int64, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		var question int64
		err := tx.QueryRowContext(ctx, "DELETE FROM question_steps WHERE id = ? RETURNING question_id", id).Scan(&question)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		return touchQuestion(ctx, tx, question, now)
	})
}
