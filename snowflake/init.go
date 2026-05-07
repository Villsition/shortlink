package snowflake

var globalSnowflake *Snowflake

func Init(workerId, datacenterId int64) error {
	st, err := NewSnowflake(workerId, datacenterId)
	if err != nil {
		return err
	}
	globalSnowflake = st
	return nil
}

func NextId() int64 {
	id, _ := globalSnowflake.NextId()
	return id
}
