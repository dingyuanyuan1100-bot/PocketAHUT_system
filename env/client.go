package env

func ClientHTTPProxy() string {
	return String("CLIENT_HTTP_PROXY")
}

func ElectricityUsername() string {
	return String("ELECTRICITY_USERNAME")
}

func ElectricityPassword() string {
	return String("ELECTRICITY_PASSWORD")
}

func JWTSecret() string {
	return String("JWT_SECRET")
}
