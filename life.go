package main

// Life is anything that can be damaged.
type Life struct {
	Health float64 // Remaining health
	Flash  float64 // Seconds left to show the hit flash
}

// damage takes dmg off Health until 0 and starts the hit flash.
func (l *Life) damage(dmg float64) {
	l.Health = max(0, l.Health-dmg)
	l.Flash = 0.12
}

// isDead reports whether there is no health left.
func (l *Life) isDead() bool {
	return l.Health <= 0
}

// fadeFlash counts the hit flash down by dt seconds.
func (l *Life) fadeFlash(dt float64) {
	l.Flash = max(0, l.Flash-dt)
}
