package org.mandelsoft.picture.ide.pic;

import com.intellij.lexer.Lexer;
import com.intellij.openapi.editor.DefaultLanguageHighlighterColors;
import com.intellij.openapi.editor.HighlighterColors;
import com.intellij.openapi.editor.colors.TextAttributesKey;
import com.intellij.openapi.fileTypes.SyntaxHighlighterBase;
import com.intellij.psi.tree.IElementType;
import org.jetbrains.annotations.NotNull;

import java.util.HashMap;
import java.util.Map;

import static com.intellij.openapi.editor.colors.TextAttributesKey.createTextAttributesKey;

/** The syntax highlighting of the PIC format. */
public final class PicSyntaxHighlighter extends SyntaxHighlighterBase {
    public static final TextAttributesKey COMMENT = createTextAttributesKey("PIC_COMMENT", DefaultLanguageHighlighterColors.LINE_COMMENT);
    public static final TextAttributesKey STRING = createTextAttributesKey("PIC_STRING", DefaultLanguageHighlighterColors.STRING);
    public static final TextAttributesKey TEMPLATE = createTextAttributesKey("PIC_TEMPLATE", DefaultLanguageHighlighterColors.TEMPLATE_LANGUAGE_COLOR);
    public static final TextAttributesKey NUMBER = createTextAttributesKey("PIC_NUMBER", DefaultLanguageHighlighterColors.NUMBER);
    public static final TextAttributesKey COLOR = createTextAttributesKey("PIC_COLOR", DefaultLanguageHighlighterColors.CONSTANT);
    public static final TextAttributesKey KEYWORD = createTextAttributesKey("PIC_KEYWORD", DefaultLanguageHighlighterColors.KEYWORD);
    public static final TextAttributesKey TYPE = createTextAttributesKey("PIC_TYPE", DefaultLanguageHighlighterColors.CLASS_NAME);
    public static final TextAttributesKey ATTRIBUTE = createTextAttributesKey("PIC_ATTRIBUTE", DefaultLanguageHighlighterColors.INSTANCE_FIELD);
    public static final TextAttributesKey NAME = createTextAttributesKey("PIC_NAME", DefaultLanguageHighlighterColors.FUNCTION_DECLARATION);
    public static final TextAttributesKey ARROW = createTextAttributesKey("PIC_ARROW", DefaultLanguageHighlighterColors.OPERATION_SIGN);
    public static final TextAttributesKey PUNCT = createTextAttributesKey("PIC_PUNCT", DefaultLanguageHighlighterColors.COMMA);
    public static final TextAttributesKey BRACES = createTextAttributesKey("PIC_BRACES", DefaultLanguageHighlighterColors.BRACES);
    public static final TextAttributesKey BAD = createTextAttributesKey("PIC_BAD", HighlighterColors.BAD_CHARACTER);

    private static final Map<IElementType, TextAttributesKey> KEYS = new HashMap<>();

    static {
        KEYS.put(PicTokenTypes.COMMENT, COMMENT);
        KEYS.put(PicTokenTypes.STRING, STRING);
        KEYS.put(PicTokenTypes.TEMPLATE, TEMPLATE);
        KEYS.put(PicTokenTypes.NUMBER, NUMBER);
        KEYS.put(PicTokenTypes.COLOR, COLOR);
        KEYS.put(PicTokenTypes.KEYWORD, KEYWORD);
        KEYS.put(PicTokenTypes.TYPE, TYPE);
        KEYS.put(PicTokenTypes.ATTRIBUTE, ATTRIBUTE);
        KEYS.put(PicTokenTypes.NAME, NAME);
        KEYS.put(PicTokenTypes.ARROW, ARROW);
        KEYS.put(PicTokenTypes.COLON, PUNCT);
        KEYS.put(PicTokenTypes.PUNCT, PUNCT);
        for (IElementType t : new IElementType[]{PicTokenTypes.LPAREN, PicTokenTypes.RPAREN, PicTokenTypes.LBRACKET,
                PicTokenTypes.RBRACKET, PicTokenTypes.LBRACE, PicTokenTypes.RBRACE}) {
            KEYS.put(t, BRACES);
        }
        KEYS.put(PicTokenTypes.BAD, BAD);
    }

    @Override
    public @NotNull Lexer getHighlightingLexer() {
        return new PicLexer();
    }

    @Override
    public TextAttributesKey @NotNull [] getTokenHighlights(IElementType tokenType) {
        return pack(KEYS.get(tokenType));
    }
}
