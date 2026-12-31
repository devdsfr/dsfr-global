package practice

import "testing"

func TestScoreCoherence(t *testing.T) {
	model := "I apply least privilege with IAM roles per ECS task, keep services in private subnets and use security groups to allow only the traffic each service needs."
	// A garbled recognizer transcript about something else entirely.
	garbled := scoreAnswerLocally(model, "and a blessed I follow a little thing for I am rules and social services only have permission they will need privacy I play simpler", nil)
	if garbled.Fluency > 70 || garbled.Grammar > 70 {
		t.Errorf("unrelated text must not read as fluent: %+v", garbled)
	}
	good := scoreAnswerLocally(model, "I apply least privilege with IAM roles for each ECS task, I keep the services in private subnets and I use security groups so each service only gets the traffic it needs.", nil)
	if good.Fluency < 85 || good.Score <= garbled.Score+20 {
		t.Errorf("a real answer must clearly beat it: good %+v garbled %+v", good, garbled)
	}
	// Descriptive rubric points match on their substance, not their verbs.
	rubric := []string{"Demonstrates openness to code review criticism", "Explains least privilege for IAM roles"}
	r := scoreAnswerLocally("", "I welcome code review criticism, it makes the code better. For IAM I follow least privilege and give each role only what it needs.", rubric)
	if r.Content != 100 {
		t.Errorf("descriptive points: content %d covered %v missed %v", r.Content, r.Covered, r.Missed)
	}
}
