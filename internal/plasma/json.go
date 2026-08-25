package plasma

type Request struct {
	ElectronTemperature *float64 `json:"electron_temperature"`

	Density *float64 `json:"density"`

	IonCharge *int `json:"ion_charge,omitempty"`
}

type Response struct {
	ElectronTemperature float64 `json:"electron_temperature"`
	Density             float64 `json:"density"`
	IonCharge           int     `json:"ion_charge"`

	DebyeLength       float64 `json:"debye_length"`
	DebyeLengthUm     float64 `json:"debye_length_um"`
	PlasmaFrequency   float64 `json:"plasma_frequency"`
	PlasmaFrequencyHz float64 `json:"plasma_frequency_hz"`
	SphereParticles   float64 `json:"debye_sphere_particles"`
	IdealPlasma       bool    `json:"ideal_plasma"`
	Coupling          string  `json:"coupling"`
	CouplingNote      string  `json:"coupling_note"`
}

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
