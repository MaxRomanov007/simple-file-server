package response

type Response struct {
	Status int    `json:"status"`
	Error  string `json:"error,omitempty"`
}

const (
	StatusOK = iota
	StatusBadRequest
	StatusNotFound
	StatusInternalError
)

func OK() Response {
	return Response{
		Status: StatusOK,
	}
}

func BadRequest(msg string) Response {
	return Response{
		Status: StatusBadRequest,
		Error:  msg,
	}
}

func NotFound(msg string) Response {
	return Response{
		Status: StatusNotFound,
		Error:  msg,
	}
}

func InternalError() Response {
	return Response{
		Status: StatusInternalError,
		Error:  "Internal error",
	}
}
