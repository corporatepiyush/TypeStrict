package rt

// TagOf reads the tag of one of the library's own unions.
func TagOf(value any) string {
	if tag, ok := tagName(value); ok {
		return tag
	}
	Unreachable()
	return ""
}

// tagName is the tag of a value of any union, the library's or a program's, if it is one.
func tagName(value any) (string, bool) {
	switch value.(type) {
	case Less:
		return "less", true
	case Equal:
		return "equal", true
	case Greater:
		return "greater", true
	case NotFound:
		return "notFound", true
	case Denied:
		return "denied", true
	case IOFailed:
		return "io", true
	case Unreachable_:
		return "unreachable", true
	case Timeout:
		return "timeout", true
	case Status:
		return "status", true
	case SyntaxError:
		return "syntax", true
	case Missing:
		return "missing", true
	case Unexpected:
		return "unexpected", true
	case Duplicate:
		return "duplicate", true
	case WrongType:
		return "wrongType", true
	case Invalid:
		return "invalid", true
	case TooLarge:
		return "tooLarge", true
	case DbFailed:
		return "database", true
	case Closed, SocketClosed:
		return "closed", true
	case SocketRefused:
		return "refused", true
	case SocketTimedOut:
		return "timedOut", true
	case SocketTooLong:
		return "tooLong", true
	case SocketFailed:
		return "failed", true
	}
	if tagged, ok := value.(interface{ Tag__() string }); ok {
		return tagged.Tag__(), true
	}
	return "", false
}

// Is reports a union's value to be this case: cheaper than comparing the tag's text.
func Is[V any](value any) bool {
	_, ok := value.(V)
	return ok
}
