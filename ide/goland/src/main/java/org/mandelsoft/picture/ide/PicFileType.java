package org.mandelsoft.picture.ide;

import com.intellij.openapi.fileTypes.LanguageFileType;
import org.mandelsoft.picture.ide.pic.PicLanguage;
import org.jetbrains.annotations.NotNull;

import javax.swing.Icon;

/**
 * The file type of PIC descriptions (.pic).
 */
public final class PicFileType extends LanguageFileType {
    public static final PicFileType INSTANCE = new PicFileType();

    private PicFileType() {
        super(PicLanguage.INSTANCE);
    }

    @Override
    public @NotNull String getName() {
        return "Picture PIC";
    }

    @Override
    public @NotNull String getDescription() {
        return "Picture description in PIC";
    }

    @Override
    public @NotNull String getDefaultExtension() {
        return "pic";
    }

    @Override
    public Icon getIcon() {
        return Descriptions.ICON;
    }

}
