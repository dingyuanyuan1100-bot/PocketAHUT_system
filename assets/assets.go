package assets

import "embed"

//go:embed templates/mail/verification_code.html
var VerificationCodeTemplate []byte

//go:embed templates/mail/low_electricity.html
var LowElectricityTemplate []byte

//go:embed templates/mail/grade_update.html
var GradeUpdateTemplate []byte

//go:embed templates/mail
var TemplatesFS embed.FS

//go:embed web/admin/dist
var AdminBuildFS embed.FS

//go:embed web/status/dist
var StatusBuildFS embed.FS
