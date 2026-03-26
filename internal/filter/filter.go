package filter

import "regexp"

var trackReject = regexp.MustCompile(
	`(?i)\b(remix|extended mix|original mix|radio edit|bootleg|flip|vip mix|club mix|dub mix|` +
		`techno mix|house mix|trance mix|bass mix|vocal mix|instrumental mix|acoustic mix|` +
		`deep mix|dark mix|hard mix|raw mix|stripped mix|` +
		`out now|free download|free dl|official audio|official video|lyric|music video|` +
		`acapella|preview|snippet|teaser)\b`)

var strongSet = regexp.MustCompile(
	`(?i)(dj set|dj mix|live set|full set|essential mix|boiler room|cercle|` +
		`radio \d|episode \d|podcast \d|` +
		`live at|live from|live @|recorded live|` +
		`@ .*(festival|club|warehouse|arena|stage)|` +
		`\ball night long\b|\banl\b|` +
		`tomorrowland|creamfields|ultra\b|edc\b|awakenings|defected|printworks|` +
		`fabric\b|berghain|amnesia|ushuaia|hi ibiza|pacha|dc10|` +
		`sonar\b|dreamstate|luminosity|transmission\b|movement\b|time warp|` +
		`mysteryland|electric zoo|parklife\b|boomtown|glastonbury|reading festival|` +
		`wireless\b|we are fstvl|hideout\b|outlook\b|exit festival|` +
		`untold\b|neversea|sunburn\b|stereosonic|burning man|` +
		`drumcode|afterlife|elrow\b|circoloco|` +
		`rampage|let it roll|hospitality|liquicity|` +
		`defqon|qlimax|thunderdome|hard bass|intents\b|decibel\b|` +
		`mixmag|hor berlin|hör|rinse\s*fm|` +
		`mainstage|main stage|closing set|opening set|warm up set|b2b.*set|b2b.*live)`)

var likelyMix = regexp.MustCompile(
	`(?i)\b(mix|set|live|episode|ep\d|radio|podcast|session|b2b|` +
		`afterlife|cercle|tomorrowland|creamfields|ultra|edc|awakenings|defected|printworks|` +
		`fabric|warehouse|club|festival|sonar|dreamstate|luminosity|transmission|` +
		`mysteryland|parklife|boomtown|glastonbury|rampage|circoloco|elrow|` +
		`defqon|qlimax|thunderdome|mainstage)\b`)

// IsTrackReject returns true if the title looks like a single track release.
func IsTrackReject(title string) bool {
	return trackReject.MatchString(title)
}

// IsStrongSet returns true if the title strongly indicates a DJ set.
func IsStrongSet(title string) bool {
	if IsTrackReject(title) {
		return false
	}
	return strongSet.MatchString(title)
}

// IsLikelyMix returns true if the title has general mix/set keywords.
func IsLikelyMix(title string) bool {
	if IsTrackReject(title) {
		return false
	}
	return likelyMix.MatchString(title)
}

// Score returns a confidence score for a title being a DJ set.
// 2 = strong set, 1 = likely mix, 0 = no signal, -1 = rejected track.
func Score(title string) int {
	if IsTrackReject(title) {
		return -1
	}
	if IsStrongSet(title) {
		return 2
	}
	if IsLikelyMix(title) {
		return 1
	}
	return 0
}
