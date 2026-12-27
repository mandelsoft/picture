package org.mandelsoft.picture.ide;

import com.intellij.openapi.util.Key;

import java.util.List;

/** The errors of the last rendering of a description (set by the preview). */
public final class Problems {
    /** A problem: line and column (1-based, 0 if unknown) and the message. */
    public record Problem(int line, int column, String message) {
    }

    /** KEY holds the problems of a description file and the modification stamp of its document they refer to. */
    public static final Key<Snapshot> KEY = Key.create("picture.problems");

    /** Snapshot are the problems of a text of a description. */
    public record Snapshot(long stamp, List<Problem> problems) {
    }

    private Problems() {
    }
}
