// Package scan performs a density sweep for Debye shielding: it
// builds a geometrically spaced set of electron densities between a
// lower and an upper bound, evaluates the Debye length and the plasma
// frequency at every sample, and reports the curve together with a
// log-log slope statistic.
//
// The samples are spaced geometrically (a constant multiplicative
// step) so the curve is uniform on a logarithmic density axis, which
// matches how shielding plots are usually drawn and makes the
// expected -1/2 power-law slope directly observable.
package scan
