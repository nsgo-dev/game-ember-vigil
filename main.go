// Command embervigil is Ember Vigil, a twelve-minute survivors-like game built with NSGo and nsgo-dev/nsgo-game.
package main

import "github.com/nsgo-dev/nsgo"

func main() {
	nsgo.Run(Root,
		nsgo.WindowSize(Project.WindowSize()),
		nsgo.WindowConstraints(Project.WindowConstraints()),
		nsgo.Appearance(Project.Appearance()),
	)
}
