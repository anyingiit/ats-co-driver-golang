package nav

import "encoding/json"

type StateMessage struct {
	Type      string    `json:"type"`
	Connected bool      `json:"connected"`
	Paused    bool      `json:"paused"`
	LngLat    LngLat    `json:"lngLat"`
	Nav       *NavState `json:"nav,omitempty"`
}

type NavState struct {
	Remaining float64 `json:"remaining"`
	Eta       float64 `json:"eta"`
	ToNext    float64 `json:"toNext"`
	OffRoute  bool    `json:"offRoute"`
}

type PosMessage struct {
	Type     string  `json:"type"`
	LngLat   LngLat  `json:"lngLat"`
	Bearing  float64 `json:"b"`
	SpeedMps float64 `json:"speed"`
}

type RouteMessage struct {
	Type     string      `json:"type"`
	Distance float64     `json:"distance"`
	Duration float64     `json:"duration"`
	Steps    []RouteStep `json:"steps"`
}

type ArrivedMessage struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

type SayMessage struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type NoticeMessage struct {
	Type    string `json:"type"`
	Level   string `json:"level"`
	Message string `json:"message"`
}

type MapDataMessage struct {
	Type string `json:"type"`
}

type NavigationServerMessage struct {
	State   *StateMessage
	Pos     *PosMessage
	Route   *RouteMessage
	Arrived *ArrivedMessage
	Say     *SayMessage
	Notice  *NoticeMessage
	MapData *MapDataMessage
}

func (m StateMessage) JSON() ([]byte, error) { return json.Marshal(m) }
func (m PosMessage) JSON() ([]byte, error)   { return json.Marshal(m) }
func (m RouteMessage) JSON() ([]byte, error) { return json.Marshal(m) }
func (m SayMessage) JSON() ([]byte, error)   { return json.Marshal(m) }

func DecodeServerMessage(b []byte) (string, error) {
	var probe struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(b, &probe); err != nil {
		return "", err
	}
	return probe.Type, nil
}
