package logForm

import (
	"GrpcMessangerApp/pkg/Constants"
	"encoding/json"
	"errors"
	"io/ioutil"
	"net/http"
	"strings"
)

type CodeResponse struct {
	Status string `json:"status"`
	Code   string `json:"code"`
}

func SendRequestToServer(email string) (string, error) {
	client := &http.Client{}
	r, err := client.Get("http://" + Constants.ServerAdress + ":4050" + "/authorize/code/" + email)
	if err != nil {
		return "", err
	}
	if r.StatusCode != 200 {
		return "", errors.New(r.Status)
	}
	var code *CodeResponse
	body, _ := ioutil.ReadAll(r.Body)
	err = json.Unmarshal(body, &code)
	if err != nil {
		return "", err
	}
	return code.Code, nil
}

func NicknameByEmail(email string) (string, error) {
	if !strings.Contains(email, "@") {
		return "", errors.New("Invalid email")
	}
	if email == "" || len(email) < 2 || len(email) > 256 {
		return "", errors.New("Invalid email")
	}
	nickname := strings.Split(email, "@")[0]
	return nickname, nil
}
