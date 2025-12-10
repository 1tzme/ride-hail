package shared

type Event interface{
	Name() string
	Payload() []byte
}
