DELETE FROM playlist_track
WHERE Trackid IN (
    SELECT Trackid FROM tracks
    WHERE MediaTypeid = (SELECT MediaTypeid FROM media_types WHERE name = 'MPEG audio file')
);

DELETE FROM invoice_items
WHERE Trackid IN (
    SELECT Trackid FROM tracks
    WHERE MediaTypeid = (SELECT MediaTypeid FROM media_types WHERE name = 'MPEG audio file')
);

DELETE FROM tracks
WHERE MediaTypeid = (SELECT MediaTypeid FROM media_types WHERE name = 'MPEG audio file');

DELETE FROM media_types
WHERE name = 'MPEG audio file';
sss