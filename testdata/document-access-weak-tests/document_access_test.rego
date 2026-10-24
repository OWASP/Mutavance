package documents.access_test

import data.documents.access

test_admin_allowed if access.allow with input as {"role": "admin"}
test_guest_denied if not access.allow with input as {"role": "guest"}
