package main

import "errors"

func Use(opener ResourceOpener, input string) (err error) {
	var r Resource
	for {
		r, err = opener()
		if err == nil {
			break
		}
		if _, ok := errors.AsType[TransientError](err); !ok {
			return err
		}
	}
	defer r.Close()
	defer func() {
		if x := recover(); x != nil {
			if frobErr, ok := x.(FrobError); ok {
				r.Defrob(frobErr.defrobTag)
			}
			err = x.(error)
		}
	}()
	r.Frob(input)
	return nil
}
