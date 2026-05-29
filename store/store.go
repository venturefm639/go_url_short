package store

import (
	"go_url_short/shortener"
)

type Store struct {
	counter  int
	urlstore map[string]string
}

func NewStore() *Store { // golang functions

	return &Store{
		urlstore: make(map[string]string), // return an address back to the store struct
		counter:  0,
	}
}

func (s *Store) Save(long_url string) string { // golang methods

	s.counter++
	shortcode := shortener.Encode(s.counter)
	s.urlstore[shortcode] = long_url

	return shortcode

}

func (sl *Store) Get(shorturl string) (string, bool) {

	long_url, ok := sl.urlstore[shorturl]

	if ok { // ok is a go keyword here  it is just like an error checker
		return long_url, true
	}
	return "", false

}
