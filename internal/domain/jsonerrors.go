package domain

type JSONError struct {
	Message string `json:"message"`
}

func (j *JSONError) Error() string {
	return j.Message
}

func NewJsonError(msg string) *JSONError {
	return &JSONError{Message: msg}
}

type ValidationError struct {
	Errors []struct {
		Location string `json:"location,omitempty"`
		Param    string `json:"param"`
		Msg      string `json:"msg"`
	} `json:"errors"`
}

func (v *ValidationError) Error() string {
	if len(v.Errors) == 0 {
		return ""
	}

	return v.Errors[0].Msg
}

func NewValidationError(location, param, msg string) *ValidationError {
	return &ValidationError{
		Errors: []struct {
			Location string `json:"location,omitempty"`
			Param    string `json:"param"`
			Msg      string `json:"msg"`
		}{
			{
				Location: location,
				Param:    param,
				Msg:      msg,
			},
		},
	}
}
