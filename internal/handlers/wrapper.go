package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/rs/zerolog/log"
)

type requestContext struct {
	context.Context
	Request *http.Request
}

type Handler[request any, response any] func(ctx requestContext, r request) (response, error)

func WrapJSONRequest[in any, out any](handler Handler[in, out]) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var request in

		err := json.NewDecoder(r.Body).Decode(&request)
		if err != nil {
			log.Err(err).Str("url", r.URL.Path).Msg("json request decode error")
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		resp, err := handler(requestContext{r.Context(), r}, request)
		if err != nil {
			// TODO: Добавить собственный тип ошибок со статусом
			log.Err(err).Str("url", r.URL.Path).Msg("internal error")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		respJson, err := json.Marshal(resp)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			log.Err(err).Msg(r.URL.Path)
			return
		}

		_, err = w.Write(respJson)
		if err != nil {
			log.Err(err).Msg(r.URL.Path)
			return
		}

		w.WriteHeader(http.StatusOK)
	})
}
