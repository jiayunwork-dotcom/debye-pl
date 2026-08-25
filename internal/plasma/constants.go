package plasma

const (
	VacuumPermittivity = 8.8541878128e-12

	BoltzmannConstant = 1.380649e-23

	ElementaryCharge = 1.602176634e-19

	ElectronMass = 9.1093837015e-31

	Pi = 3.14159265358979323846264338327950288
)

const TwoPi = 2 * Pi

const CoulombFactor = ElementaryCharge * ElementaryCharge / (4 * Pi * VacuumPermittivity)

const electronMassTimesPermittivity = ElectronMass * VacuumPermittivity
