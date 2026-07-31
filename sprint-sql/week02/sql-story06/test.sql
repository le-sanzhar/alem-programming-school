SELECT * FROM playlist_track WHERE playlistid = 
    (SELECT playlistid FROM playlists WHERE name = 'Classical');
