package helpers

import "time"

func Retry(attempts int, fn func() error) error {
	var err error
	for i := 0; i < attempts; i++ {
		err = fn()
		if err == nil {
			return nil
		}
		time.Sleep(time.Second * time.Duration(1<<i))
	}
	return err
}