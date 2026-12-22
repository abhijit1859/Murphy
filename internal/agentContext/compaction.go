package agentcontext

import (
 
	"github.com/abhijit1859/internal/types"
)

const CompactionThreshold=8000
const KeepRecentMessages = 5

func ShouldCompact(messages []types.Message) bool{
	tokens:=EstimateTokens(messages)
	return tokens>=CompactionThreshold
}


func SplitMessages(
    messages []types.Message,
    keepRecent int,
) ([]types.Message, []types.Message) {

    if keepRecent < 1 {
        keepRecent = 1
    }

    if len(messages) <= keepRecent {
        return nil, messages
    }

    splitIndex := len(messages) - keepRecent

    // Avoid separating tool calls from tool results.
    for splitIndex > 0 &&
        len(messages[splitIndex].ToolResults) > 0 {

        splitIndex--
    }

    older := messages[:splitIndex]
    recent := messages[splitIndex:]

    return older, recent
}

func Compact(model Summarizer,messages []types.Message) ([]types.Message,error){
	if(!ShouldCompact(messages)){
		return messages,nil
	}

	older,recent:=SplitMessages(messages,KeepRecentMessages)

	if len(older)==0{
		return  messages,nil
	}

	summary,err:=Summarize(model,older)

	if err!=nil{
		return messages,err
	}

	compacted:=make([]types.Message,0,len(recent)+1)

	 compacted = append(compacted, types.Message{
        Role: "user",
        Content: "Summary of previous conversation:\n" +
            summary,
			IsSummary: true,
    })

	compacted=append(compacted, recent...)

	return compacted,nil
}