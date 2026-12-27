package org.mandelsoft.picture.ide.pic;

import com.intellij.lang.Commenter;

/** Line comments of the PIC format (Ctrl+/). */
public final class PicCommenter implements Commenter {
    @Override
    public String getLineCommentPrefix() {
        return "# ";
    }

    @Override
    public String getBlockCommentPrefix() {
        return null;
    }

    @Override
    public String getBlockCommentSuffix() {
        return null;
    }

    @Override
    public String getCommentedBlockCommentPrefix() {
        return null;
    }

    @Override
    public String getCommentedBlockCommentSuffix() {
        return null;
    }
}
