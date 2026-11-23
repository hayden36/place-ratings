package turnstile

type CFTurnstileResponse struct {
	Success    bool     `json:"success"`
	Messages   []string `json:"messages"`
	ErrorCodes []string `json:"error-codes"`
}

type CfTurnstileSiteVerify struct {
	Secret   string `json:"secret"`
	Response string `json:"response"`
}
