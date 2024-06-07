package docker

import (
	"io"
    "fmt"
    "bytes"
	"encoding/json"
    "golang.org/x/net/context"
    "github.com/docker/docker/client"
)

type JSONMessage struct {
    Error string `json:"error"`
}

func Load(tar []byte) error {
    c, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
    if err != nil {
        return err
    }

    res, err := c.ImageLoad(context.Background(), bytes.NewReader(tar), true)
    if err != nil {
        return  err
    }
    defer res.Body.Close()

    body, err := io.ReadAll(res.Body)
    if err != nil {
        return err
    }

    message := &JSONMessage{}
    err = json.Unmarshal(body, message)
    if err != nil {
        return err
    }

    if len(message.Error) > 0 {
        return fmt.Errorf("%s", message.Error)
    }

    return nil
}
