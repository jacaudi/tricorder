package fixture

// Secret holds a sensitive string.
type Secret string

type apiClient struct {
	token Secret
}

func newAPIClient(s Secret) apiClient { return apiClient{token: s} }
