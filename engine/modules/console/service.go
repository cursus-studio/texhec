package console

type Service interface {
	// disables service
	Disable()

	PrintPermanent(string)
	Print(string)
	Flush()
}
