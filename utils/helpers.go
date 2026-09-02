package utils

func StringValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func StringPointer(s string) *string {
	return &s
}

func StringPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
