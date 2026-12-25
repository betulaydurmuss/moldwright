// Package check looks a mold over: names that do not exist, questions
// nobody uses, files that are never written and output that no compiler
// would accept.
package check

// Levels, worst first.
const (
	Bad  = "bad"
	Warn = "warn"
	Info = "info"
)

// Check is an entry of the catalog.
type Check struct {
	Code  string `json:"code"`
	Level string `json:"level"`
	Title string `json:"title"`
	Why   string `json:"why"`
	Fix   string `json:"fix"`
}

// Checks lists what is looked for.
var Checks = []Check{
	{"template-error", Bad, "A template cannot be read", "The mold cannot be cast at all.", "Correct the tag on the line named; every if and for needs an end."},
	{"unknown-name", Bad, "A name that no question has", "Rendering stops there as soon as the line is reached, which may only happen with rare answers.", "Correct the name or add the question."},
	{"asked-later", Bad, "A question refers to a later one", "Questions are settled in order, so the later answer is not known yet.", "Move the question below the one it refers to."},
	{"unknown-part", Bad, "An include of a part that is not there", "Rendering stops at the include.", "Add the file under parts/ or correct the name."},
	{"unknown-option", Bad, "A comparison with an option the question does not offer", "The condition can never hold, so what it guards is never written.", "Write the option as mold.json has it."},
	{"bad-answers", Bad, "Defaults or samples that the questions refuse", "Whoever accepts the defaults cannot cast the mold.", "Correct the default or the sample, or loosen the limits."},
	{"bad-path", Bad, "A file name that cannot be written", "Some answers lead to an empty name, out of the project, or to a name some systems refuse.", "Use kebab or slug in file names, and limit the answer with a pattern."},
	{"name-clash", Bad, "Two files with the same name", "One would overwrite the other.", "Give one of them another name or a condition."},
	{"render-error", Bad, "Rendering fails with some answers", "The mold works with other answers, so this is easy to miss.", "Look at the case named in Trials and handle the empty value."},
	{"broken-output", Bad, "A finished file that cannot be read", "The project does not build with these answers.", "Open the case in Trials; often a comma, a bracket or an import depends on an answer."},
	{"unused-question", Warn, "An answer nobody uses", "People are asked for something that changes nothing.", "Use it or remove the question."},
	{"unused-part", Warn, "A part nobody includes", "It suggests text that no project has.", "Include it or delete it."},
	{"idle-rule", Warn, "A rule that matches no file", "What it asks for does not happen, often because a file was renamed.", "Correct the glob or remove the rule."},
	{"never-written", Warn, "A file no trial has written", "Its condition does not hold with any pair of answers.", "Correct the condition, or add a sample that reaches it."},
	{"unrendered-tag", Warn, "A tag in a file that is only copied", "The tag ends up in the project as it is.", "Add .mold to the name of the file."},
	{"secret-question", Warn, "A question for a secret", "Answers are kept in the lock file, which is meant to be committed.", "Leave a placeholder and let the program read the secret from its environment."},
	{"plain-script", Info, "A script that is not executable", "It has to be started through its shell.", "Add a rule with \"executable\": true."},
	{"untidy-go", Info, "Go code that gofmt would change", "The first save in an editor changes the file, and an update then takes it for edited.", "Run gofmt on the output and carry the change back."},
	{"no-samples", Info, "No sample answers", "Trials have to make answers up and miss special ones.", "Add samples/<name>.json with answers of a real project."},
	{"no-help", Info, "A question without title and help", "Whoever casts the mold has to guess what is meant.", "Add a title, and help where it is not obvious."},
}

// ByCode finds an entry of the catalog.
func ByCode(code string) Check {
	for _, c := range Checks {
		if c.Code == code {
			return c
		}
	}
	return Check{Code: code, Level: Info, Title: code}
}
