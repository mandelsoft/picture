package org.mandelsoft.picture.ide.pic;

import com.intellij.lang.BracePair;
import com.intellij.lang.PairedBraceMatcher;
import com.intellij.psi.PsiFile;
import com.intellij.psi.tree.IElementType;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

/** The brackets of the PIC format. */
public final class PicBraceMatcher implements PairedBraceMatcher {
    private static final BracePair[] PAIRS = {
            new BracePair(PicTokenTypes.LPAREN, PicTokenTypes.RPAREN, false),
            new BracePair(PicTokenTypes.LBRACKET, PicTokenTypes.RBRACKET, true),
            new BracePair(PicTokenTypes.LBRACE, PicTokenTypes.RBRACE, true),
    };

    @Override
    public BracePair @NotNull [] getPairs() {
        return PAIRS;
    }

    @Override
    public boolean isPairedBracesAllowedBeforeType(@NotNull IElementType lbraceType, @Nullable IElementType contextType) {
        return true;
    }

    @Override
    public int getCodeConstructStart(PsiFile file, int openingBraceOffset) {
        return openingBraceOffset;
    }
}
