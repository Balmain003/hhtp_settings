package middleware

import (
	"log"
	"net/http"
	"time"
)

func Logging(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		start := time.Now()

		wrapper := &WrapperWriter{

			ResponseWriter: w,

			StatusCode: 0,
		}

		next.ServeHTTP(wrapper, r)

		// Если статус не был установлен, считаем его 200

		if wrapper.StatusCode == 0 {

			wrapper.StatusCode = http.StatusOK

		}

		log.Println(wrapper.StatusCode, r.Method, r.URL.Path, time.Since(start))

	})

}
