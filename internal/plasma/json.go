package plasma

// Request is the JSON body accepted by POST /api/debye. Field names
// follow underscore naming so the wire contract stays readable for
// scripting clients.
type Request struct {
	// ElectronTemperature in kelvin. Required, must be positive.
	ElectronTemperature *float64 `json:"electron_temperature"`

	// Density in m^-3. Required, must be positive.
	Density *float64 `json:"density"`

	// IonCharge is optional; missing means 1.
	IonCharge *int `json:"ion_charge,omitempty"`
}

// Response is the JSON body returned by POST /api/debye. It echoes
// the input and adds every derived quantity.
type Response struct {
	ElectronTemperature float64 `json:"electron_temperature"`
	Density             float64 `json:"density"`
	IonCharge           int     `json:"ion_charge"`

	DebyeLength         float64 `json:"debye_length"`
	DebyeLengthUm       float64 `json:"debye_length_um"`
	PlasmaFrequency     float64 `json:"plasma_frequency"`
	PlasmaFrequencyHz   float64 `json:"plasma_frequency_hz"`
	SphereParticles     float64 `json:"debye_sphere_particles"`
	IdealPlasma         bool    `json:"ideal_plasma"`
	Coupling            string  `json:"coupling"`
	CouplingNote        string  `json:"coupling_note"`
}

// ParseRequest converts a decoded Request into an Input, applying the
// defaults (ion charge) and the shared validation.
func ParseRequest(req Request) (Input, error) {
	if req.ElectronTemperature == nil {
		return Input{}, invalidField("electron_temperature", "is required")
	}
	if req.Density == nil {
		return Input{}, invalidField("density", "is required")
	}
	z := DefaultIonCharge
	if req.IonCharge != nil {
		z = *req.IonCharge
	}
	return ParseInput(*req.ElectronTemperature, *req.Density, z)
}

// ToResponse renders a result as the API response shape.
func ToResponse(r Result) Response {
	return Response{
		ElectronTemperature: r.Input.ElectronTemperature,
		Density:             r.Input.Density,
		IonCharge:           r.Input.IonCharge,
		DebyeLength:         r.DebyeLength,
		DebyeLengthUm:       r.DebyeLengthUm,
		PlasmaFrequency:     r.PlasmaFrequency,
		PlasmaFrequencyHz:   r.PlasmaFrequencyHz,
		SphereParticles:     r.SphereParticles,
		IdealPlasma:         r.IdealPlasma,
		Coupling:            r.Coupling.String(),
		CouplingNote:        r.CouplingNote,
	}
}
