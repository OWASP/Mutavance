package documents.access_test

import data.documents.access

test_admin_allowed if access.allow with input as {"role": "admin"}
test_guest_denied if not access.allow with input as {"role": "guest"}
test_editor_read if access.allow with input as {"role": "editor", "action": "read"}
test_editor_write_denied if not access.allow with input as {"role": "editor", "action": "write"}
test_editor_locked_denied if not access.allow with input as {"role": "editor", "action": "read", "locked": true}
test_oversized_document_flagged if access.too_large with input as {"size": 101}
test_limit_size_not_flagged if not access.too_large with input as {"size": 100}
test_tiny_document_not_flagged if not access.too_large with input as {"size": 1}

test_viewer_read_denied if not access.allow with input as {"role": "viewer", "action": "read"}
