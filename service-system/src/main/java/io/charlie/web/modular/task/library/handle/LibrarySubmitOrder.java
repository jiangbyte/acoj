package io.charlie.web.modular.task.library.handle;

import java.math.BigInteger;
import java.util.Date;

/**
 * 样本库只保留更新的提交：先比 submitTime，相同再比 submitId。
 */
public final class LibrarySubmitOrder {
    private LibrarySubmitOrder() {
    }

    public static boolean incomingShouldReplace(Date existingTime, String existingSubmitId,
                                                Date incomingTime, String incomingSubmitId) {
        if (incomingSubmitId != null && incomingSubmitId.equals(existingSubmitId)) {
            return true;
        }
        if (existingTime == null && (existingSubmitId == null || existingSubmitId.isBlank())) {
            return true;
        }
        if (incomingTime != null && existingTime != null) {
            int timeCmp = incomingTime.compareTo(existingTime);
            if (timeCmp != 0) {
                return timeCmp > 0;
            }
        } else if (incomingTime != null) {
            return true;
        } else if (existingTime != null) {
            return false;
        }
        return compareSubmitId(incomingSubmitId, existingSubmitId) > 0;
    }

    static int compareSubmitId(String left, String right) {
        if (left == null && right == null) {
            return 0;
        }
        if (left == null) {
            return -1;
        }
        if (right == null) {
            return 1;
        }
        if (isNumeric(left) && isNumeric(right)) {
            return new BigInteger(left).compareTo(new BigInteger(right));
        }
        return left.compareTo(right);
    }

    private static boolean isNumeric(String value) {
        if (value.isEmpty()) {
            return false;
        }
        for (int i = 0; i < value.length(); i++) {
            if (!Character.isDigit(value.charAt(i))) {
                return false;
            }
        }
        return true;
    }
}
