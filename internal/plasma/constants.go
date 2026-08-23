package plasma

// Physical constants used by the Debye shielding formulas. They are
// the 2019 SI redefinition values, all expressed in base units.
const (
	// VacuumPermittivity is the electric constant epsilon_0 in F/m.
	VacuumPermittivity = 8.8541878128e-12

	// BoltzmannConstant is the Boltzmann constant k in J/K.
	BoltzmannConstant = 1.380649e-23

	// ElementaryCharge is the elementary charge e in coulomb.
	ElementaryCharge = 1.602176634e-19

	// ElectronMass is the electron rest mass in kg.
	ElectronMass = 9.1093837015e-31

	// Pi is the ratio of a circle's circumference to its diameter.
	Pi = 3.14159265358979323846264338327950288
)

// TwoPi is 2*Pi, used when converting an angular frequency into a
// cyclic frequency.
const TwoPi = 2 * Pi

// CoulombFactor is e^2 / (4*Pi*epsilon_0), the Coulomb coupling
// constant for two elementary charges in vacuum, in J*m. It is used
// by the coupling diagnostics.
const CoulombFactor = ElementaryCharge * ElementaryCharge / (4 * Pi * VacuumPermittivity)

// electronMassTimesPermittivity is me*epsilon_0, kept as a single
// constant so the plasma frequency stays dimensionally obvious and
// the same value is reused everywhere.
const electronMassTimesPermittivity = ElectronMass * VacuumPermittivity
