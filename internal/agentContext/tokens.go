package agentcontext

import "github.com/abhijit1859/internal/types"

func EstimateTokens(messages []types.Message) int{
	total:=0
	for _,msg:=range messages{
		total+=len(msg.Content)
		total+=len(msg.Role)
	}

	return (total+3)/4;
}

