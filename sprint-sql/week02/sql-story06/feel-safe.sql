BEGIN TRANSACTION;

INSERT INTO genres (name)
VALUES ('Podcast');

DELETE FROM playlists
WHERE PlaylistId NOT IN (SELECT PlaylistId FROM playlist_track);


INSERT INTO albums (Title, ArtistId)
VALUES ('Witcher', 7);

COMMIT;
