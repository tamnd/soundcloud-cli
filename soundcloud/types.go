package soundcloud

// Track is a SoundCloud track.
type Track struct {
	Rank         int    `json:"rank"          csv:"rank"          tsv:"rank"`
	ID           int    `json:"id"            csv:"id"            tsv:"id"`
	Title        string `json:"title"         csv:"title"         tsv:"title"`
	Artist       string `json:"artist"        csv:"artist"        tsv:"artist"`
	Genre        string `json:"genre"         csv:"genre"         tsv:"genre"`
	Duration     int    `json:"duration_ms"   csv:"duration_ms"   tsv:"duration_ms"`
	Likes        int    `json:"likes"         csv:"likes"         tsv:"likes"`
	Plays        int    `json:"plays"         csv:"plays"         tsv:"plays"`
	Reposts      int    `json:"reposts"       csv:"reposts"       tsv:"reposts"`
	CreatedAt    string `json:"created_at"    csv:"created_at"    tsv:"created_at"`
	URL          string `json:"url"           csv:"url"           tsv:"url"`
}

// User is a SoundCloud user/artist profile.
type User struct {
	Rank        int    `json:"rank"         csv:"rank"         tsv:"rank"`
	ID          int    `json:"id"           csv:"id"           tsv:"id"`
	Username    string `json:"username"     csv:"username"     tsv:"username"`
	DisplayName string `json:"display_name" csv:"display_name" tsv:"display_name"`
	City        string `json:"city"         csv:"city"         tsv:"city"`
	Country     string `json:"country"      csv:"country"      tsv:"country"`
	Followers   int    `json:"followers"    csv:"followers"    tsv:"followers"`
	Following   int    `json:"following"    csv:"following"    tsv:"following"`
	Tracks      int    `json:"tracks"       csv:"tracks"       tsv:"tracks"`
	URL         string `json:"url"          csv:"url"          tsv:"url"`
}

// Playlist is a SoundCloud playlist/set.
type Playlist struct {
	Rank        int    `json:"rank"         csv:"rank"         tsv:"rank"`
	ID          int    `json:"id"           csv:"id"           tsv:"id"`
	Title       string `json:"title"        csv:"title"        tsv:"title"`
	Artist      string `json:"artist"       csv:"artist"       tsv:"artist"`
	TrackCount  int    `json:"track_count"  csv:"track_count"  tsv:"track_count"`
	Likes       int    `json:"likes"        csv:"likes"        tsv:"likes"`
	CreatedAt   string `json:"created_at"   csv:"created_at"   tsv:"created_at"`
	URL         string `json:"url"          csv:"url"          tsv:"url"`
}
