package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/rs/zerolog/log"
)

type requestContext struct {
	context.Context
	Request *http.Request
}

type HandlerError struct {
	error
	message string
	status  int
}

type Handler[request any, response any] func(ctx requestContext, r request) (response, error)

func WrapJSONRequest[in any, out any](handler Handler[in, out]) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var request in

		err := json.NewDecoder(r.Body).Decode(&request)
		if err != nil && err != io.EOF { // GET запросы могут приходить без body в таком случае будет io.EOF
			w.WriteHeader(http.StatusBadRequest)
			log.Err(err).Str("url", r.URL.Path).Msg("json request decode error")

			_, err := w.Write([]byte(fmt.Sprintf(`{"error":"%v"}`, err)))
			if err != nil {
				log.Err(err).Str("url", r.URL.Path).Msg("error on err message repose write")
				return
			}
			return
		}

		resp, err := handler(requestContext{r.Context(), r}, request)
		if err != nil {
			var handlerErr HandlerError
			if errors.As(err, &handlerErr) {
				w.WriteHeader(handlerErr.status)
				log.Err(err).Str("url", r.URL.Path).Msg(handlerErr.message)

				// Сообщения об ошибках можно сделать более информативными, если добавить больше полей и сериализацию в JSON
				// Здесь JSON делается вручную просто для примера
				_, err := w.Write([]byte(fmt.Sprintf(`{"error":"%s"}`, handlerErr.message)))
				if err != nil {
					log.Err(err).Str("url", r.URL.Path).Msg("error on err message repose write")
					return
				}
			} else {
				w.WriteHeader(http.StatusInternalServerError)
				log.Err(err).Str("url", r.URL.Path).Msg("handler internal error")
			}
			return
		}

		respJson, err := json.Marshal(resp)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			log.Err(err).Str("url", r.URL.Path).Msg("json response encode error")
			return
		}

		_, err = w.Write(respJson)
		if err != nil {
			log.Err(err).Str("url", r.URL.Path).Msg("error on repose write")
			return
		}

		w.WriteHeader(http.StatusOK)
	})
}
