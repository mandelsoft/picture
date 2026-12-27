package org.mandelsoft.picture.ide.pic;

import com.intellij.lexer.LexerBase;
import com.intellij.psi.tree.IElementType;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import java.util.regex.Pattern;

/**
 * The lexer of the PIC format for the highlighting, following the lexer of
 * the Go frontend (pkg/frontends/pic/lexer.go): words are runs of
 * characters that are no white space, punctuation or quotes, ${...}
 * templates are parts of words, # starts a comment at the beginning of a
 * line or after white space if followed by white space.
 */
public final class PicLexer extends LexerBase {
    private static final String PUNCT = ":;,=()[]{}";
    // numbers, also with units, percentages and sizes (80x30)
    private static final Pattern NUMBER = Pattern.compile("[-+]?(\\d+\\.?\\d*|\\.\\d+)([a-z%]*)?(x[-+]?(\\d+\\.?\\d*|\\.\\d+)[a-z%]*)?");
    private static final Pattern COLOR = Pattern.compile("#[0-9a-fA-F]{3,8}");

    private CharSequence buf;
    private int end;
    private int start;
    private int pos;
    private IElementType type;

    @Override
    public void start(@NotNull CharSequence buffer, int startOffset, int endOffset, int initialState) {
        buf = buffer;
        end = endOffset;
        pos = startOffset;
        advance();
    }

    @Override
    public int getState() {
        return 0;
    }

    @Override
    public @Nullable IElementType getTokenType() {
        return type;
    }

    @Override
    public int getTokenStart() {
        return start;
    }

    @Override
    public int getTokenEnd() {
        return pos;
    }

    @Override
    public @NotNull CharSequence getBufferSequence() {
        return buf;
    }

    @Override
    public int getBufferEnd() {
        return end;
    }

    @Override
    public void advance() {
        start = pos;
        if (pos >= end) {
            type = null;
            return;
        }
        type = scan();
    }

    private char at(int i) {
        return i < end ? buf.charAt(i) : 0;
    }

    private static boolean space(char c) {
        return c == ' ' || c == '\t' || c == '\r' || c == '\n';
    }

    private IElementType scan() {
        char c = buf.charAt(pos);
        if (space(c) || c == '\\' && restBlank(pos + 1)) {
            while (pos < end && (space(at(pos)) || at(pos) == '\\' && restBlank(pos + 1))) {
                pos++;
            }
            return PicTokenTypes.WHITE_SPACE;
        }
        if (c == '#' && commentStart(pos)) {
            while (pos < end && at(pos) != '\n') {
                pos++;
            }
            return PicTokenTypes.COMMENT;
        }
        if (c == '"' || c == '\'') {
            pos++;
            while (pos < end && at(pos) != c && at(pos) != '\n') {
                pos += at(pos) == '\\' ? 2 : 1;
            }
            if (at(pos) == c) {
                pos++;
            }
            pos = Math.min(pos, end);
            return PicTokenTypes.STRING;
        }
        if (c == '-' && at(pos + 1) == '>' || c == '<' && at(pos + 1) == '-') {
            pos += 2;
            if (c == '<' && at(pos) == '>') {
                pos++;
            }
            return PicTokenTypes.ARROW;
        }
        int p = PUNCT.indexOf(c);
        if (p >= 0) {
            pos++;
            switch (c) {
                case ':':
                    return PicTokenTypes.COLON;
                case '(':
                    return PicTokenTypes.LPAREN;
                case ')':
                    return PicTokenTypes.RPAREN;
                case '[':
                    return PicTokenTypes.LBRACKET;
                case ']':
                    return PicTokenTypes.RBRACKET;
                case '{':
                    return PicTokenTypes.LBRACE;
                case '}':
                    return PicTokenTypes.RBRACE;
                default:
                    return PicTokenTypes.PUNCT;
            }
        }
        if (c == '$' && at(pos + 1) == '{' && pos == start) {
            template();
            if (pos >= end || wordEnd(pos)) {
                return PicTokenTypes.TEMPLATE;
            }
        }
        // a word
        while (pos < end) {
            char d = at(pos);
            if (d == '$' && at(pos + 1) == '{') {
                template();
                continue;
            }
            if (d == ':' && qualifiedColon(start, pos)) {
                pos++;
                continue;
            }
            if (wordEnd(pos)) {
                break;
            }
            pos++;
        }
        if (pos == start) {
            pos++;
            return PicTokenTypes.BAD;
        }
        String w = buf.subSequence(start, pos).toString();
        if (w.contains("${")) {
            return PicTokenTypes.TEMPLATE;
        }
        if (NUMBER.matcher(w).matches()) {
            return PicTokenTypes.NUMBER;
        }
        if (COLOR.matcher(w).matches()) {
            return PicTokenTypes.COLOR;
        }
        if (PicWords.is("keywords", w)) {
            return PicTokenTypes.KEYWORD;
        }
        if (PicWords.is("types", w)) {
            return PicTokenTypes.TYPE;
        }
        if (PicWords.is("attributes", w)) {
            return PicTokenTypes.ATTRIBUTE;
        }
        // a name: a word followed by a colon (a: box, the name of a style)
        int q = pos;
        while (q < end && (at(q) == ' ' || at(q) == '\t')) {
            q++;
        }
        if (at(q) == ':' && q < end) {
            return PicTokenTypes.NAME;
        }
        return PicTokenTypes.WORD;
    }

    private boolean wordEnd(int i) {
        char d = at(i);
        return space(d) || d == '"' || d == '\'' || PUNCT.indexOf(d) >= 0
                || d == '-' && at(i + 1) == '>' && i > start;
    }

    // template skips a ${...} template (nested braces and quoted strings)
    private void template() {
        pos += 2;
        int depth = 1;
        while (pos < end && depth > 0) {
            char d = at(pos);
            if (d == '"' || d == '\'') {
                pos++;
                while (pos < end && at(pos) != d) {
                    pos += at(pos) == '\\' ? 2 : 1;
                }
            } else if (d == '{') {
                depth++;
            } else if (d == '}') {
                depth--;
            }
            pos++;
        }
        pos = Math.min(pos, end);
    }

    private boolean restBlank(int i) {
        for (; i < end && at(i) != '\n'; i++) {
            if (at(i) != ' ' && at(i) != '\t' && at(i) != '\r') {
                return false;
            }
        }
        return true;
    }

    private boolean commentStart(int i) {
        if (i > 0 && !(at(i - 1) == ' ' || at(i - 1) == '\t' || at(i - 1) == '\n')) {
            return false;
        }
        if (i + 1 >= end) {
            return true;
        }
        switch (at(i + 1)) {
            case ' ':
            case '\t':
            case '\r':
            case '\n':
            case '#':
            case '!':
                return true;
            default:
        }
        int j = i - 1;
        while (j >= 0 && (at(j) == ' ' || at(j) == '\t')) {
            j--;
        }
        return j < 0 || at(j) == '\n';
    }

    private static boolean isStart(char c) {
        return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z';
    }

    private boolean qualifiedColon(int s, int p) {
        if (p == s || p + 1 >= end || !isStart(at(p + 1)) || !(isStart(at(p - 1)) || Character.isDigit(at(p - 1))) || !isStart(at(s))) {
            return false;
        }
        for (int i = s; i < p; i++) {
            char d = at(i);
            if (!(isStart(d) || Character.isDigit(d) || d == ':')) {
                return false;
            }
        }
        return true;
    }
}
