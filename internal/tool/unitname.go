package tool

import "regexp"

// unitName matches one concrete systemd unit. An empty template instance
// (foo@.service) does not match.
var unitName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9:_.\-]*(\@[A-Za-z0-9_.\-]+)?\.(service|socket|target|timer|mount|automount|swap|path|slice|scope)$`)

func validUnit(name string) bool {
	return unitName.MatchString(name)
}

// timeText is the allowed shape of journalctl --since/--until values.
var timeText = regexp.MustCompile(`^[A-Za-z0-9:+\-., ]{1,64}$`)

func validTimeText(s string) bool {
	return timeText.MatchString(s)
}

func validGrep(s string) bool {
	if s == "" || len(s) > 200 {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return false
		}
		switch r {
		case ';', '|', '&', '`', '$', '\\':
			return false
		}
	}
	return true
}
