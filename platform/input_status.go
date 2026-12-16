package platform

// InputStatus explains the current local input state. It never requests
// permissions, starts a hook or changes either computer's control grant.
func InputStatus() string {
	return readInputAccess().status()
}

type inputAccess struct {
	protected, running                       bool
	needAccessibility, needMonitor, needPost bool
}

func (a inputAccess) status() string {
	switch {
	case a.protected:
		return "protected"
	case a.needAccessibility:
		return "accessibility"
	case a.needMonitor:
		return "monitoring"
	case a.needPost:
		return "post"
	case !a.running:
		return "retry"
	default:
		return "ready"
	}
}
