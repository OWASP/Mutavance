package documents.access

default allow := false

allow if {
	input.role == "admin"
}

allow if {
	input.role == "editor"
	input.action == "read"
	not input.locked
}

too_large if input.size > 100
