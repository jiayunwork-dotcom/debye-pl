// Package plasma implements the Debye shielding core: the electron
// Debye length, the electron plasma frequency and the number of
// particles inside a Debye sphere, together with the ideal-plasma
// criterion based on that number.
//
// All quantities use SI units: temperature in kelvin, density in
// particles per cubic metre, length in metres and angular frequency
// in radians per second. The formulas follow the cold-plasma textbook
// convention where the ion contribution to the Debye length is left
// out, so the Debye length depends only on the electron population.
package plasma
