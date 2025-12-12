CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

--SEPARATOR--

DROP TRIGGER IF EXISTS update_categories_modtime ON categories;

--SEPARATOR--

CREATE TRIGGER update_categories_modtime BEFORE UPDATE ON categories FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();

--SEPARATOR--

-- Trigger untuk update waktu pada tabel hadiths
DROP TRIGGER IF EXISTS update_hadiths_modtime ON hadiths;

--SEPARATOR--

CREATE TRIGGER update_hadiths_modtime BEFORE UPDATE ON hadiths FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();

--SEPARATOR--

DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'readonly_user') THEN
        CREATE ROLE readonly_user WITH LOGIN PASSWORD 'readonly_password';
    END IF;
END
$$;

--SEPARATOR--

-- Pastikan nama database sesuai dengan yang ada di init.go (khalif_hadeed_db)
GRANT CONNECT ON DATABASE "khalif_hadeed_db" TO readonly_user;

--SEPARATOR--

GRANT USAGE ON SCHEMA public TO readonly_user;

--SEPARATOR--

GRANT SELECT ON ALL TABLES IN SCHEMA public TO readonly_user;

--SEPARATOR--

ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON TABLES TO readonly_user;  