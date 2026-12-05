package main

import "log"

func Try[T any, R any](operationTag string, fn func(arg T) (R, error), arg T) R {
	result, err := fn(arg)
	if err != nil {
		log.Fatalln(operationTag, "failed:", err)
	}
	return result
}

func TryAny[R any](operationTag string, fn func() (R, error)) R {
	result, err := fn()
	if err != nil {
		log.Fatalln(operationTag, "failed:", err)
	}
	return result
}

func TryOrDefault[T any, R any](fn func(arg T) (R, error), arg T, defaultVal R) R {
	if result, err := fn(arg); err == nil {
		return result
	}
	return defaultVal
}

func TryAnyOrDefault[R any](fn func() (R, error), defaultVal R) R {
	if result, err := fn(); err == nil {
		return result
	}
	return defaultVal
}
