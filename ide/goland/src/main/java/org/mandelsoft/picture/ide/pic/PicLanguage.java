package org.mandelsoft.picture.ide.pic;

import com.intellij.lang.Language;

/** The PIC format of picture descriptions. */
public final class PicLanguage extends Language {
    public static final PicLanguage INSTANCE = new PicLanguage();

    private PicLanguage() {
        super("PicturePIC");
    }

    @Override
    public String getDisplayName() {
        return "Picture PIC";
    }
}
