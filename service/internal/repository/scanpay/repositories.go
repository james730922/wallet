package scanpay

func New() *Repositories {
	return &Repositories{
		ScanPay: newScanPayRepository(),
		Mapping: newScanPayMappingRepository(),
		Record:  newScanPayRecordRepository(),
	}
}

type Repositories struct {
	ScanPay ScanPayRepository
	Mapping ScanPayMappingRepository
	Record  ScanPayRecordRepository
}
