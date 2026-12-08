package com.google.android.play.agesignals;

public final class AgeSignalsResult {
    private final Integer userStatus;
    private final Integer ageLower;
    private final Integer ageUpper;
    private final String installId;
    private final Integer ageRangeSource;
    private final Object significantChangeStatus;

    private AgeSignalsResult(Builder b) {
        this.userStatus = b.userStatus;
        this.ageLower = b.ageLower;
        this.ageUpper = b.ageUpper;
        this.installId = b.installId;
        this.ageRangeSource = b.ageRangeSource;
        this.significantChangeStatus = b.significantChangeStatus;
    }

    public static Builder builder() {
        return new Builder();
    }

    public Integer userStatus() { return userStatus; }
    public Integer ageLower() { return ageLower; }
    public Integer ageUpper() { return ageUpper; }
    public String installId() { return installId; }
    public Integer ageRangeSource() { return ageRangeSource; }
    public Object significantChangeStatus() { return significantChangeStatus; }

    public static final class Builder {
        private Integer userStatus;
        private Integer ageLower;
        private Integer ageUpper;
        private String installId;
        private Integer ageRangeSource;
        private Object significantChangeStatus;

        public Builder setUserStatus(Integer v) { this.userStatus = v; return this; }
        public Builder setAgeLower(Integer v) { this.ageLower = v; return this; }
        public Builder setAgeUpper(Integer v) { this.ageUpper = v; return this; }
        public Builder setInstallId(String v) { this.installId = v; return this; }
        public Builder setAgeRangeSource(Integer v) { this.ageRangeSource = v; return this; }
        public Builder setSignificantChangeStatus(Object v) { this.significantChangeStatus = v; return this; }

        public AgeSignalsResult build() {
            return new AgeSignalsResult(this);
        }
    }
}
