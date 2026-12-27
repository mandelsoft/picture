package org.mandelsoft.picture.ide.pic;

import com.intellij.extapi.psi.ASTWrapperPsiElement;
import com.intellij.extapi.psi.PsiFileBase;
import com.intellij.lang.ASTNode;
import com.intellij.lang.ParserDefinition;
import com.intellij.lang.PsiParser;
import com.intellij.lexer.Lexer;
import com.intellij.openapi.fileTypes.FileType;
import com.intellij.openapi.project.Project;
import com.intellij.psi.FileViewProvider;
import com.intellij.psi.PsiElement;
import com.intellij.psi.PsiFile;
import com.intellij.psi.tree.IFileElementType;
import com.intellij.psi.tree.TokenSet;
import org.jetbrains.annotations.NotNull;
import org.mandelsoft.picture.ide.PicFileType;

/**
 * A flat PSI of PIC files (the tokens only): the structure is checked by
 * the renderer (the errors of the preview are marked in the editor).
 */
public final class PicParserDefinition implements ParserDefinition {
    private static final IFileElementType FILE = new IFileElementType(PicLanguage.INSTANCE);

    @Override
    public @NotNull Lexer createLexer(Project project) {
        return new PicLexer();
    }

    @Override
    public @NotNull PsiParser createParser(Project project) {
        return (root, builder) -> {
            var marker = builder.mark();
            while (!builder.eof()) {
                builder.advanceLexer();
            }
            marker.done(root);
            return builder.getTreeBuilt();
        };
    }

    @Override
    public @NotNull IFileElementType getFileNodeType() {
        return FILE;
    }

    @Override
    public @NotNull TokenSet getCommentTokens() {
        return PicTokenTypes.COMMENTS;
    }

    @Override
    public @NotNull TokenSet getStringLiteralElements() {
        return PicTokenTypes.STRINGS;
    }

    @Override
    public @NotNull PsiElement createElement(ASTNode node) {
        return new ASTWrapperPsiElement(node);
    }

    @Override
    public @NotNull PsiFile createFile(@NotNull FileViewProvider viewProvider) {
        return new PsiFileBase(viewProvider, PicLanguage.INSTANCE) {
            @Override
            public @NotNull FileType getFileType() {
                return PicFileType.INSTANCE;
            }

            @Override
            public String toString() {
                return "PIC file";
            }
        };
    }
}
