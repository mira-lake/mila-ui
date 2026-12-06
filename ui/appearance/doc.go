// Package appearance provides caller-owned theme picking and full appearance
// settings panels composed from Mila UI settings, choice, picker, slider, and
// preview primitives.
//
// The package never creates, retains, or adopts a window *theme.Appearance,
// never reads or writes disk preferences, and never applies window zoom or
// motion policies itself. Hosts pass theme.AppearanceOptions and SettingsValue
// by value and apply updates from the change callbacks on the window model.
package appearance
