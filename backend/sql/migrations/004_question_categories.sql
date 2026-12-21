CREATE TABLE IF NOT EXISTS question_categories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL UNIQUE,
    description TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Hubungkan tabel question_bank ke kategori
ALTER TABLE question_bank ADD COLUMN IF NOT EXISTS category_id UUID REFERENCES question_categories(id) ON DELETE SET NULL;

-- Seed default categories for demo
INSERT INTO question_categories (name, description) VALUES 
('Matematika', 'Bank Soal untuk pelajaran Matematika dan sains terkait'),
('Bahasa Inggris', 'Bank Soal untuk pelajaran Bahasa Inggris dan bahasa asing')
ON CONFLICT (name) DO NOTHING;
