CREATE TABLE rock_stars (
    RockStarId INTEGER PRIMARY KEY AUTOINCREMENT,
    StageName VARCHAR(50) NOT NULL UNIQUE CHECK (LENGTH(StageName) BETWEEN 3 AND 50),
    BandName TEXT,
    YearsActive INTEGER DEFAULT 1 CHECK (YearsActive BETWEEN 1 AND 70),
    GuitarBrandPreference VARCHAR(50) CHECK (GuitarBrandPreference IN ('Fender', 'Gibson', 'Ibanez', 'PRS', 'Gretsch', 'ESP', 'Jackson', 'Other')),
    MonthlyRoyalties DECIMAL(8, 2) DEFAULT 0 CHECK (MonthlyRoyalties >= 0),
    CareerStartDate DATE DEFAULT CURRENT_DATE,
    ArtistId INTEGER NOT NULL,
    GenreId INTEGER NOT NULL,
    FOREIGN KEY (ArtistId) REFERENCES artists(ArtistId),
    FOREIGN KEY (GenreId) REFERENCES genres(GenreId)
);
