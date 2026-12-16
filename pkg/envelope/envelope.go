package envelope

import "encoding/json/v2"

type Response struct {
	Success bool           `json:"success"`
	Data    map[string]any `json:"data"`
	Error   string         `json:"error"`
}

func structToMap(v any) (map[string]any, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	err = json.Unmarshal(data, &result)

	return result, err
}

func SuccessResponse(data any) Response {
	obj, err := structToMap(data)
	if err != nil {
		return Response{Success: false, Error: err.Error()}
	}
	return Response{Success: true, Data: obj}
}

func ErrorResponse(err error) Response {
	return Response{Success: false, Error: err.Error()}
}
