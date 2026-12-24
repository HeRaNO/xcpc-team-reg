package redis

func makeEmailUserIDKey(email string) string  { return "UID:" + email }
func makeEmailTokenKey(email string) string   { return "EMAILTOKEN:" + email }
func makeEmailRequestKey(email string) string { return "EMAILREQ:" + email }
func makeEmailActionKey(email string) string  { return "EMAILACTION:" + email }
func makeSessionKey(sid string) string        { return "SESSION:" + sid }
