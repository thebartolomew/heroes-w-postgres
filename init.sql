CREATE TABLE heroes (
                        id SERIAL PRIMARY KEY,
                        external_id INTEGER UNIQUE,
                        name VARCHAR(255) NOT NULL,
                        slug TEXT,
                        powerstats JSONB,
                        appearance JSONB,
                        biography JSONB,
                        work JSONB,
                        connections JSONB,
                        images JSONB,
                        created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);