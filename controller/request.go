package controller

import (
	"bytes"
	"encoding/json/v2"
)

type RequestType string

const (
	RequestJoin                 RequestType = "join"
	RequestLeave                RequestType = "leave"
	RequestDeleteAccount        RequestType = "deleteAccount"
	RequestEnterLobby           RequestType = "enterLobby"
	RequestExitLobby            RequestType = "exitLobby"
	RequestCreateGameRoom       RequestType = "createRoom"
	RequestDestroyGameRoom      RequestType = "destroyRoom"
	RequestJoinGameRoom         RequestType = "joinRoom"
	RequestKickFromGameRoom     RequestType = "kickFromRoom"
	RequestHireMercenary        RequestType = "hireMercenary"
	RequestDismissMercenary     RequestType = "dismissMercenary"
	RequestLeaveGameRoom        RequestType = "leaveRoom"
	RequestLobbyStatus          RequestType = "lobbyStatus"
	RequestMercenariesStatus    RequestType = "mercenariesStatus"
	RequestRoomStatus           RequestType = "roomStatus"
	RequestConfiguratorAction   RequestType = "configuratorAction"
	RequestServerStatus         RequestType = "serverStatus"
	RequestUserStatus           RequestType = "userStatus"
	RequestShopStatus           RequestType = "shopStatus"
	RequestShopAction           RequestType = "shopAction"
	RequestQuestsStatus         RequestType = "questsStatus"
	RequestQuestAction          RequestType = "questAction"
	RequestStartGame            RequestType = "startGame"
	RequestLeaveGame            RequestType = "leaveGame"
	RequestGameAction           RequestType = "gameAction"
	RequestNextGamePhase        RequestType = "nextGamePhase"
	RequestGameState            RequestType = "gameState"
	RequestSetPlayerInfo        RequestType = "setPlayerInfo"
	RequestPlayerInfo           RequestType = "playerInfo"
	RequestApplyForAJob         RequestType = "applyForAJob"
	RequestQuitJob              RequestType = "quitJob"
	RequestCompleteJob          RequestType = "completeJob"
	RequestJobsStatus           RequestType = "jobsStatus"
	RequestSwitchUnit           RequestType = "switchUnit"
	RequestGameChatState        RequestType = "gameChatState"
	RequestGameChatMessage      RequestType = "gameChatMessage"
	RequestLobbyChatState       RequestType = "lobbyChatState"
	RequestLobbyChatMessage     RequestType = "lobbyChatMessage"
	RequestLobbyChatParticipant RequestType = "lobbyChatParticipant"
)

type Request struct {
	Type RequestType `json:"type"`
	Id   string      `json:"id"`
	Data []byte      `json:"-"`
}

type ParseableRequestData interface {
	*Request | *GameActionRequestData | *CreateGameRoomRequestData | *KickFromGameRoomRequestData | *JoinRequestData |
		*JoinGameRoomRequestData | *ShopActionRequestData | *ConfiguratorActionRequestData |
		*GameNextPhaseRequestData | *ApplyForAJobRequestData | *SwitchUnitRequestData | *SetPlayerInfoRequestData |
		*ChatMessageRequestData | *QuestsActionRequestData | *GameRoomHireMercenaryRequestData | *GameRoomDismissMercenaryRequestData
}

func parseRequestData[T ParseableRequestData](data T, requestRaw []byte) T {
	err := json.Unmarshal(requestRaw, data)
	if err == nil {
		return data
	}
	return nil
}

func parseRequest(r []byte) *Request {
	var typeStr string
	var idStr string
	var last int
	if len(r) < 10 || !bytes.Equal(r[:9], []byte(`{"type":"`)) {
		return nil
	}
	r = r[9:]
	last = len(r) - 1
	for i, c := range r {
		if i == last {
			return nil
		} else if c == '"' {
			typeStr = string(r[:i])
			r = r[i+1:]
			break
		}
	}
	if len(r) < 8 || !bytes.Equal(r[:7], []byte(`,"id":"`)) {
		return nil
	}
	r = r[7:]
	last = len(r) - 1
	for i, c := range r {
		if i == last {
			return nil
		} else if c == '"' {
			idStr = string(r[:i])
			r = r[i+1:]
			break
		}
	}
	if len(r) == 1 && r[0] == '}' {
		return &Request{
			Type: RequestType(typeStr),
			Id:   idStr,
		}
	}
	if len(r) < 10 || !bytes.Equal(r[:9], []byte(`,"data":{`)) {
		return nil
	}
	r = r[8:]
	last = len(r) - 1
	n := 0
	inQuotes := false
	for i, c := range r {
		if c == '"' && (i == 0 || r[i-1] != '\\') {
			inQuotes = !inQuotes
		}
		if !inQuotes {
			switch c {
			case '{':
				n++
			case '}':
				n--
			}
		}
		if i == last {
			return nil
		}
		if n == 0 {
			if i+1 != last || r[i+1] != '}' {
				return nil
			}
			r = r[:i+1]
			break
		}
	}
	return &Request{
		Type: RequestType(typeStr),
		Id:   idStr,
		Data: r,
	}
}
