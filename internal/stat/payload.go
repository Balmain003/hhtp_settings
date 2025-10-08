package stat

type GetStatResponese struct {
	Period string  `json:"period"`
	Sum    float64 `json:"sum"`
}
