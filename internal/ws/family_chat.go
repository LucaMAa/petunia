package ws

import (
	"encoding/json"
	"log"
	"petunia/internal/config"
	response "petunia/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/olahol/melody"
)

var FamilyChatMelody = melody.New()

func FamilyChatHandler(isMember func(familyID, userID uuid.UUID) (bool, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		familyID, err := uuid.Parse(c.Query("family_id"))
		if err != nil {
			response.BadRequest(c, "invalid family_id")
			return
		}
		token := c.Query("token")
		if token == "" {
			response.Unauthorized(c, "missing token")
			return
		}
		claims, err := config.ParseToken(token)
		if err != nil {
			response.Unauthorized(c, "invalid token")
			return
		}
		member, err := isMember(familyID, claims.UserID)
		if err != nil {
			response.InternalError(c, err)
			return
		}
		if !member {
			response.Forbidden(c)
			return
		}

		FamilyChatMelody.HandleRequestWithKeys(c.Writer, c.Request, map[string]interface{}{
			"family_id": familyID.String(),
		})
	}
}

func BroadcastFamilyChatMessage(familyID uuid.UUID, payload interface{}) {
	data, err := json.Marshal(Message{Event: EventFamilyChatMessage, Payload: payload})
	if err != nil {
		log.Printf("[ws] family chat marshal error: %v", err)
		return
	}
	if err := FamilyChatMelody.BroadcastFilter(data, func(session *melody.Session) bool {
		value, ok := session.Get("family_id")
		return ok && value == familyID.String()
	}); err != nil {
		log.Printf("[ws] family chat broadcast error: %v", err)
	}
}
