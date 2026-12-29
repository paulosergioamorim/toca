# zsh completion for toca: projects by name, from any directory, and directories
_toca() {
    setopt localoptions extendedglob
    [[ $CURRENT == 2 || $CURRENT == 3 && $words[2] == (-d|--check) ]] || return 1
    if [[ $PREFIX != (*/*|\~*) ]]; then
        local name dir
        local -i i width=0
        local -a names labels dirs
        while IFS=$'\t' read -r name dir; do
            [[ $name == (#i)${(b)PREFIX}* ]] || continue
            names+=("$name")
            dirs+=("$dir")
            (( ${(m)#name} > width )) && width=${(m)#name}
        done < <(command toca --projects 2>/dev/null)
        if (( $#dirs )); then
            # (m) pads by the width on screen, not by the number of characters
            for (( i = 1; i <= $#dirs; i++ )); do
                labels+=("${(mr:width:)names[i]}  ${(D)dirs[i]}")
            done
            # -U: the names were matched above, but the paths are inserted
            compadd -U -l -d labels -a dirs
            # without it, zsh would insert the common prefix of the paths
            (( $#dirs > 1 )) && compstate[insert]=menu
            return 0
        fi
    fi
    _files -/
}
compdef _toca toca
