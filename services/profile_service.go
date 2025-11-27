package services

// Minimal profile service stubs so handlers compile.
// You can later wire these to a real repository.

type Profile struct {
	Email    string `json:"email"`
	Username string `json:"username"`
}

func GetProfile(email string) (Profile, error) {
	// TODO: implement fetching profile from DB
	return Profile{Email: email, Username: ""}, nil
}

func UpdateProfile(email, username string) (Profile, error) {
	// TODO: implement updating profile in DB
	return Profile{Email: email, Username: username}, nil
}
