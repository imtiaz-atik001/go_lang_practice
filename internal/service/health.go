package service

type Health struct{}

func NewHealth() *Health {
	return &Health{}
}

func (s *Health) WelcomeMessage() string {
	return "Welcome!"
}

func (s *Health) Status() map[string]string {
	return map[string]string{"status": "ok"}
}
