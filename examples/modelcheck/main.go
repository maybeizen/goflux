// Command modelcheck demonstrates offline usage of the GoFlux model package.
package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/maybeizen/goflux/model"
)

type channelPatch struct {
	Name  model.Optional[string] `json:"name,omitzero"`
	Topic model.Nullable[string] `json:"topic,omitzero"`
}

func main() {
	id, err := model.ParseSnowflake("1234567890123456789")
	if err != nil {
		log.Fatal(err)
	}

	patch := channelPatch{
		Name:  model.Some("announcements"),
		Topic: model.Null[string](),
	}
	payload, err := json.Marshal(patch)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Channel %s patch: %s\n", id, payload)
}
