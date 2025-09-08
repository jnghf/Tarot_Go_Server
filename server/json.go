package server

import (
	"encoding/json"

	"Tarot_Go_Server/common"
)

type Card struct {
	Genre int
	Value int
}

type ActionPayload struct {
	ActionType string `json:"actionType"`
	Arg1       string `json:"arg1"`
	Arg2       string `json:"arg2"`
}

type CnxPayload struct {
	CnxType string `json:"cnxType"`
	Id      int    `json:"cnxId"`
	Nom     string `json:"cnxNom"`
}

type DataPayload struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Int3Payload struct {
	CardType string `json:"cardType"`
	Pos      int    `json:"pos"`
	Genre    int    `json:"genre"`
	Value    int    `json:"value"`
}

type CardsPayload struct {
	CardsType string `json:"cardType"`
	Pos       int    `json:"pos"`
	Cards     []Card `json:"cards"`
}

type ScorePayload struct {
	ScoreType string `json:"scoreType"`
	Scores    [4]int `json:"scores"`
}

/*
Construction Msg au format JSON
*/
func buildJsonMsg(typeMsg string, typeAct string, args ...interface{}) common.Message {
	var msg common.Message
	////#log.Println("TYPEMSG ", typeMsg)  ////
	switch typeMsg {
	case "cnx":
		msge := CnxPayload{
			CnxType: typeAct,
			Id:      args[0].(int),
			Nom:     args[1].(string),
		}
		payload, _ := json.Marshal(msge)
		msg = common.Message{
			Type:    typeMsg,
			Payload: payload,
		}

	case "action", "cdeGroupe":
		msge := ActionPayload{
			ActionType: typeAct,
			Arg1:       args[0].(string),
			Arg2:       args[1].(string),
		}
		payload, _ := json.Marshal(msge)
		msg = common.Message{
			Type:    typeMsg,
			Payload: payload,
		}

	case "int3":
		msge := Int3Payload{
			CardType: typeAct,
			Pos:      args[0].(int),
			Genre:    args[1].(int),
			Value:    args[2].(int),
		}
		payload, _ := json.Marshal(msge)
		msg = common.Message{
			Type:    typeMsg,
			Payload: payload,
		}

	case "cartes":
		msge := CardsPayload{
			CardsType: typeAct,
			Pos:       args[0].(int),
			Cards:     args[1].([]Card),
		}
		payload, _ := json.Marshal(msge)
		msg = common.Message{
			Type:    typeMsg,
			Payload: payload,
		}

	case "scores":
		msge := ScorePayload{
			ScoreType: typeAct,
			Scores:    args[0].([4]int),
		}
		payload, _ := json.Marshal(msge)
		msg = common.Message{
			Type:    typeMsg,
			Payload: payload,
		}

	default:
		//#log.Println("DEFAULT") ///////
	}
	return msg
}

/*
Protection si Ecritures Websocket simultanéées
*/
func SafeWriteJSON(cl *common.Client, msg common.Message) error {
	cl.Mu.Lock()
	defer cl.Mu.Unlock()
	////#log.Println(msg.Type, msg.Payload) ///P
	return cl.Conn.WriteJSON(msg)
}
