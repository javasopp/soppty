package sshconn

// This runs before the cwd encoder temporarily selects LC_ALL=C. It inspects
// the actual interactive environment after user profiles, not an exec channel.
const inputEnvironmentFunction = `__soppty_input_report() {
    [[ -n '__SOPPTY_INPUT_TOKEN__' ]] || return 0
    local _soppty_input_now="${LC_ALL-}|${LC_CTYPE-}|${LANG-}"
    local _soppty_input_map _soppty_input_try _soppty_input_count
    if [[ ${_soppty_input_key-} != "$_soppty_input_now" || -z ${_soppty_input_charset-} ]]; then
        _soppty_input_key=$_soppty_input_now
        _soppty_input_charset=unknown
        _soppty_input_locale=
        if command -v locale >/dev/null 2>&1; then
            _soppty_input_map=$(LC_ALL="${LC_ALL-}" LC_CTYPE="${LC_CTYPE-}" LANG="${LANG-}" command locale charmap 2>/dev/null) || _soppty_input_map=
            case $_soppty_input_map in
                UTF-8|UTF8|utf-8|utf8) _soppty_input_charset=utf8 ;;
                '') ;;
                *) _soppty_input_charset=other ;;
            esac
            if [[ $_soppty_input_charset != utf8 ]]; then
                _soppty_input_count=0
                for _soppty_input_try in C.UTF-8 C.utf8 en_US.UTF-8 en_US.utf8 $(command locale -a 2>/dev/null); do
                    (( ++_soppty_input_count ))
                    (( _soppty_input_count <= 64 )) || break
                    case $_soppty_input_try in
                        ''|*[!a-zA-Z0-9_.@-]*) continue ;;
                    esac
                    (( ${#_soppty_input_try} <= 128 )) || continue
                    _soppty_input_map=$(LC_ALL="$_soppty_input_try" command locale charmap 2>/dev/null) || continue
                    case $_soppty_input_map in
                        UTF-8|UTF8|utf-8|utf8) _soppty_input_locale=$_soppty_input_try; break ;;
                    esac
                done
            fi
        fi
    fi
    printf '\033]777;soppty-input;__SOPPTY_INPUT_TOKEN__;%s;%s\007' "$_soppty_input_charset" "$_soppty_input_locale"
}
`
