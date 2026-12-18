package syncmetadata

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type (
	Controller func(w http.ResponseWriter, r *http.Request)

	Endpoints struct {
		GetSyncMetadata Controller
	}

	Response struct {
		Status int         `json:"status"`
		Data   interface{} `json:"data"`
		Err    string      `json:"error,omitempty"`
	}
)

func MakeEndpoints(s Service) Endpoints {
	return Endpoints{
		GetSyncMetadata: makeGetSyncMetadataEndpoint(s),
	}
}

func makeGetSyncMetadataEndpoint(s Service) Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		actualizacion, err := s.GetSyncMetadata()
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(&Response{Status: 500, Err: "internal server error"})
			return
		}

		fmt.Printf("Última actualización de la tabla %s: %v\n", *actualizacion.Tabla, actualizacion.UltimaActualizacion)

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(&Response{Status: 200, Data: actualizacion})
	}
}
