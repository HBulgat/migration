package model

// MigrationTaskStatus represents the 7 progressive migration stages (1-7).
type MigrationTaskStatus int

const (
	StatusOld                 MigrationTaskStatus = 1
	StatusValidationGray      MigrationTaskStatus = 2
	StatusValidationAll       MigrationTaskStatus = 3
	StatusGoLiveGray          MigrationTaskStatus = 4
	StatusGoLiveAll           MigrationTaskStatus = 5
	StatusDecommissioningGray MigrationTaskStatus = 6
	StatusDecommissioningAll  MigrationTaskStatus = 7
)

func (s MigrationTaskStatus) IsValid() bool {
	return s >= StatusOld && s <= StatusDecommissioningAll
}
