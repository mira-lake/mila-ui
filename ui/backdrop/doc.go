// Package backdrop provides restrained, interactive decorative backdrops that
// paint behind caller-provided content without intercepting foreground input.
//
// Backdrops own only transient pointer trail and exit-transition state and
// request zero animation frames while at rest or settled dismissed. They derive
// all resting, active, and exit colors from theme.TokensOf(c) across Moon
// Light, Moon Dark, and OLED Pure Black appearances, and respect window and
// system reduced-motion preferences via ui/motion.
package backdrop
