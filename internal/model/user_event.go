package model

type UserEvent struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (e *UserEvent) GetId() string {
	return e.ID
}
