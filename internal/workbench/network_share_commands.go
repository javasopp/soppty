package workbench

import (
	"fmt"
	"strings"
)

var localProxyVariables = [...]string{"http_proxy", "https_proxy", "HTTP_PROXY", "HTTPS_PROXY"}

// The backup is kept in the user's shell, so stopping the tunnel never has to
// guess or overwrite proxy settings that existed before it was enabled.
func localProxyEnableCommand(port uint16) string {
	if port == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("if [ \"${SOPPTY_PROXY_ACTIVE-}\" != 1 ] && [ \"${SOPPTY_PROXY_ACTIVE+x}")
	for _, name := range localProxyVariables {
		fmt.Fprintf(&b, "${SOPPTY_PROXY_%s_SET+x}${SOPPTY_PROXY_%s_VALUE+x}", name, name)
	}
	b.WriteString("\" = '' ]; then\n")
	for _, name := range localProxyVariables {
		fmt.Fprintf(&b, "SOPPTY_PROXY_%s_SET=${%s+x}; SOPPTY_PROXY_%s_VALUE=${%s-}\n", name, name, name, name)
	}
	b.WriteString("SOPPTY_PROXY_ACTIVE=1\nelse\n  printf '%s\\n' 'Soppty proxy backup already exists; settings unchanged.' >&2\nfi\n")
	b.WriteString("if [ \"${SOPPTY_PROXY_ACTIVE-}\" = 1 ]; then\n")
	for _, name := range localProxyVariables {
		fmt.Fprintf(&b, "export %s='http://127.0.0.1:%d'\n", name, port)
	}
	b.WriteString("fi")
	return b.String()
}

func localProxyDisableCommand() string {
	var b strings.Builder
	b.WriteString("if [ \"${SOPPTY_PROXY_ACTIVE-}\" = 1 ]; then\n")
	for _, name := range localProxyVariables {
		fmt.Fprintf(&b, "if [ \"${SOPPTY_PROXY_%s_SET-}\" = x ]; then export %s=\"${SOPPTY_PROXY_%s_VALUE-}\"; else unset %s; fi\n", name, name, name, name)
		fmt.Fprintf(&b, "unset SOPPTY_PROXY_%s_SET SOPPTY_PROXY_%s_VALUE\n", name, name)
	}
	b.WriteString("unset SOPPTY_PROXY_ACTIVE\nfi")
	return b.String()
}
