package org.mandelsoft.picture.ide.pic;

import com.intellij.psi.TokenType;
import com.intellij.psi.tree.IElementType;
import com.intellij.psi.tree.TokenSet;

/** The token types of the PIC lexer. */
public interface PicTokenTypes {
    IElementType COMMENT = new IElementType("COMMENT", PicLanguage.INSTANCE);
    IElementType STRING = new IElementType("STRING", PicLanguage.INSTANCE);
    IElementType TEMPLATE = new IElementType("TEMPLATE", PicLanguage.INSTANCE);
    IElementType NUMBER = new IElementType("NUMBER", PicLanguage.INSTANCE);
    IElementType COLOR = new IElementType("COLOR", PicLanguage.INSTANCE);
    IElementType KEYWORD = new IElementType("KEYWORD", PicLanguage.INSTANCE);
    IElementType TYPE = new IElementType("TYPE", PicLanguage.INSTANCE);
    IElementType ATTRIBUTE = new IElementType("ATTRIBUTE", PicLanguage.INSTANCE);
    IElementType NAME = new IElementType("NAME", PicLanguage.INSTANCE);
    IElementType WORD = new IElementType("WORD", PicLanguage.INSTANCE);
    IElementType ARROW = new IElementType("ARROW", PicLanguage.INSTANCE);
    IElementType COLON = new IElementType("COLON", PicLanguage.INSTANCE);
    IElementType PUNCT = new IElementType("PUNCT", PicLanguage.INSTANCE);
    IElementType LPAREN = new IElementType("(", PicLanguage.INSTANCE);
    IElementType RPAREN = new IElementType(")", PicLanguage.INSTANCE);
    IElementType LBRACKET = new IElementType("[", PicLanguage.INSTANCE);
    IElementType RBRACKET = new IElementType("]", PicLanguage.INSTANCE);
    IElementType LBRACE = new IElementType("{", PicLanguage.INSTANCE);
    IElementType RBRACE = new IElementType("}", PicLanguage.INSTANCE);
    IElementType WHITE_SPACE = TokenType.WHITE_SPACE;
    IElementType BAD = TokenType.BAD_CHARACTER;

    TokenSet COMMENTS = TokenSet.create(COMMENT);
    TokenSet STRINGS = TokenSet.create(STRING);
}
