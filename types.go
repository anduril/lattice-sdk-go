// Code generated from our API definition. DO NOT EDIT.

package Lattice

import (
	json "encoding/json"
	fmt "fmt"
	internal "github.com/anduril/lattice-sdk-go/v5/internal"
	big "math/big"
	time "time"
)

var (
	acmDetailsFieldAcmType        = big.NewInt(1 << 0)
	acmDetailsFieldAcmDescription = big.NewInt(1 << 1)
)

type AcmDetails struct {
	AcmType *AcmDetailsAcmType `json:"acmType,omitempty" url:"acmType,omitempty"`
	// Used for loosely typed associations, such as assignment to a specific fires unit.
	//
	//	Limit to 150 characters.
	AcmDescription *string `json:"acmDescription,omitempty" url:"acmDescription,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AcmDetails) GetAcmType() *AcmDetailsAcmType {
	if a == nil {
		return nil
	}
	return a.AcmType
}

func (a *AcmDetails) GetAcmDescription() *string {
	if a == nil {
		return nil
	}
	return a.AcmDescription
}

func (a *AcmDetails) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AcmDetails) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetAcmType sets the AcmType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AcmDetails) SetAcmType(acmType *AcmDetailsAcmType) {
	a.AcmType = acmType
	a.require(acmDetailsFieldAcmType)
}

// SetAcmDescription sets the AcmDescription field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AcmDetails) SetAcmDescription(acmDescription *string) {
	a.AcmDescription = acmDescription
	a.require(acmDetailsFieldAcmDescription)
}

func (a *AcmDetails) UnmarshalJSON(data []byte) error {
	type unmarshaler AcmDetails
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AcmDetails(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AcmDetails) MarshalJSON() ([]byte, error) {
	type embed AcmDetails
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AcmDetails) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

type AcmDetailsAcmType string

const (
	AcmDetailsAcmTypeAcmDetailTypeInvalid     AcmDetailsAcmType = "ACM_DETAIL_TYPE_INVALID"
	AcmDetailsAcmTypeAcmDetailTypeLandingZone AcmDetailsAcmType = "ACM_DETAIL_TYPE_LANDING_ZONE"
)

func NewAcmDetailsAcmTypeFromString(s string) (AcmDetailsAcmType, error) {
	switch s {
	case "ACM_DETAIL_TYPE_INVALID":
		return AcmDetailsAcmTypeAcmDetailTypeInvalid, nil
	case "ACM_DETAIL_TYPE_LANDING_ZONE":
		return AcmDetailsAcmTypeAcmDetailTypeLandingZone, nil
	}
	var t AcmDetailsAcmType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AcmDetailsAcmType) Ptr() *AcmDetailsAcmType {
	return &a
}

// A target relationship is the inverse of TrackedBy; a one-way relation
//
//	from sensor to target, indicating track(s) currently prioritized by a robot.
type ActiveTarget struct {

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *ActiveTarget) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *ActiveTarget) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

func (a *ActiveTarget) UnmarshalJSON(data []byte) error {
	type unmarshaler ActiveTarget
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = ActiveTarget(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *ActiveTarget) MarshalJSON() ([]byte, error) {
	type embed ActiveTarget
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *ActiveTarget) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	agentFieldEntityID = big.NewInt(1 << 0)
)

// Represents an agent capable of processing tasks.
type Agent struct {
	// Entity ID of the agent.
	EntityID *string `json:"entityId,omitempty" url:"entityId,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *Agent) GetEntityID() *string {
	if a == nil {
		return nil
	}
	return a.EntityID
}

func (a *Agent) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *Agent) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetEntityID sets the EntityID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *Agent) SetEntityID(entityID *string) {
	a.EntityID = entityID
	a.require(agentFieldEntityID)
}

func (a *Agent) UnmarshalJSON(data []byte) error {
	type unmarshaler Agent
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = Agent(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *Agent) MarshalJSON() ([]byte, error) {
	type embed Agent
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *Agent) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	alertFieldAlertCode        = big.NewInt(1 << 0)
	alertFieldDescription      = big.NewInt(1 << 1)
	alertFieldLevel            = big.NewInt(1 << 2)
	alertFieldActivatedTime    = big.NewInt(1 << 3)
	alertFieldActiveConditions = big.NewInt(1 << 4)
)

// An alert informs operators of critical events related to system performance and mission
//
//	execution. An alert is produced as a result of one or more alert conditions.
type Alert struct {
	// Short, machine-readable code that describes this alert. This code is intended to provide systems off-asset
	//
	//	with a lookup key to retrieve more detailed information about the alert.
	AlertCode *string `json:"alertCode,omitempty" url:"alertCode,omitempty"`
	// Human-readable description of this alert. The description is intended for display in the UI for human
	//
	//	understanding and should not be used for machine processing. If the description is fixed and the vehicle controller
	//	provides no dynamic substitutions, then prefer lookup based on alert_code.
	Description *string `json:"description,omitempty" url:"description,omitempty"`
	// Alert level (Warning, Caution, or Advisory).
	Level *AlertLevel `json:"level,omitempty" url:"level,omitempty"`
	// Time at which this alert was activated.
	ActivatedTime *time.Time `json:"activatedTime,omitempty" url:"activatedTime,omitempty"`
	// Set of conditions which have activated this alert.
	ActiveConditions []*AlertCondition `json:"activeConditions,omitempty" url:"activeConditions,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *Alert) GetAlertCode() *string {
	if a == nil {
		return nil
	}
	return a.AlertCode
}

func (a *Alert) GetDescription() *string {
	if a == nil {
		return nil
	}
	return a.Description
}

func (a *Alert) GetLevel() *AlertLevel {
	if a == nil {
		return nil
	}
	return a.Level
}

func (a *Alert) GetActivatedTime() *time.Time {
	if a == nil {
		return nil
	}
	return a.ActivatedTime
}

func (a *Alert) GetActiveConditions() []*AlertCondition {
	if a == nil {
		return nil
	}
	return a.ActiveConditions
}

func (a *Alert) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *Alert) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetAlertCode sets the AlertCode field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *Alert) SetAlertCode(alertCode *string) {
	a.AlertCode = alertCode
	a.require(alertFieldAlertCode)
}

// SetDescription sets the Description field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *Alert) SetDescription(description *string) {
	a.Description = description
	a.require(alertFieldDescription)
}

// SetLevel sets the Level field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *Alert) SetLevel(level *AlertLevel) {
	a.Level = level
	a.require(alertFieldLevel)
}

// SetActivatedTime sets the ActivatedTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *Alert) SetActivatedTime(activatedTime *time.Time) {
	a.ActivatedTime = activatedTime
	a.require(alertFieldActivatedTime)
}

// SetActiveConditions sets the ActiveConditions field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *Alert) SetActiveConditions(activeConditions []*AlertCondition) {
	a.ActiveConditions = activeConditions
	a.require(alertFieldActiveConditions)
}

func (a *Alert) UnmarshalJSON(data []byte) error {
	type embed Alert
	var unmarshaler = struct {
		embed
		ActivatedTime *internal.DateTime `json:"activatedTime,omitempty"`
	}{
		embed: embed(*a),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*a = Alert(unmarshaler.embed)
	a.ActivatedTime = unmarshaler.ActivatedTime.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *Alert) MarshalJSON() ([]byte, error) {
	type embed Alert
	var marshaler = struct {
		embed
		ActivatedTime *internal.DateTime `json:"activatedTime,omitempty"`
	}{
		embed:         embed(*a),
		ActivatedTime: internal.NewOptionalDateTime(a.ActivatedTime),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *Alert) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	alertConditionFieldConditionCode = big.NewInt(1 << 0)
	alertConditionFieldDescription   = big.NewInt(1 << 1)
)

// A condition which may trigger an alert.
type AlertCondition struct {
	// Short, machine-readable code that describes this condition. This code is intended to provide systems off-asset
	//
	//	with a lookup key to retrieve more detailed information about the condition.
	ConditionCode *string `json:"conditionCode,omitempty" url:"conditionCode,omitempty"`
	// Human-readable description of this condition. The description is intended for display in the UI for human
	//
	//	understanding and should not be used for machine processing. If the description is fixed and the vehicle controller
	//	provides no dynamic substitutions, then prefer lookup based on condition_code.
	Description *string `json:"description,omitempty" url:"description,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AlertCondition) GetConditionCode() *string {
	if a == nil {
		return nil
	}
	return a.ConditionCode
}

func (a *AlertCondition) GetDescription() *string {
	if a == nil {
		return nil
	}
	return a.Description
}

func (a *AlertCondition) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AlertCondition) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetConditionCode sets the ConditionCode field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AlertCondition) SetConditionCode(conditionCode *string) {
	a.ConditionCode = conditionCode
	a.require(alertConditionFieldConditionCode)
}

// SetDescription sets the Description field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AlertCondition) SetDescription(description *string) {
	a.Description = description
	a.require(alertConditionFieldDescription)
}

func (a *AlertCondition) UnmarshalJSON(data []byte) error {
	type unmarshaler AlertCondition
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AlertCondition(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AlertCondition) MarshalJSON() ([]byte, error) {
	type embed AlertCondition
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AlertCondition) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

// Alert level (Warning, Caution, or Advisory).
type AlertLevel string

const (
	AlertLevelAlertLevelInvalid  AlertLevel = "ALERT_LEVEL_INVALID"
	AlertLevelAlertLevelAdvisory AlertLevel = "ALERT_LEVEL_ADVISORY"
	AlertLevelAlertLevelCaution  AlertLevel = "ALERT_LEVEL_CAUTION"
	AlertLevelAlertLevelWarning  AlertLevel = "ALERT_LEVEL_WARNING"
)

func NewAlertLevelFromString(s string) (AlertLevel, error) {
	switch s {
	case "ALERT_LEVEL_INVALID":
		return AlertLevelAlertLevelInvalid, nil
	case "ALERT_LEVEL_ADVISORY":
		return AlertLevelAlertLevelAdvisory, nil
	case "ALERT_LEVEL_CAUTION":
		return AlertLevelAlertLevelCaution, nil
	case "ALERT_LEVEL_WARNING":
		return AlertLevelAlertLevelWarning, nil
	}
	var t AlertLevel
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AlertLevel) Ptr() *AlertLevel {
	return &a
}

var (
	aliasesFieldAlternateIDs = big.NewInt(1 << 0)
	aliasesFieldName         = big.NewInt(1 << 1)
)

// Available for any Entities with alternate ids in other systems.
type Aliases struct {
	AlternateIDs []*AlternateID `json:"alternateIds,omitempty" url:"alternateIds,omitempty"`
	// The best available version of the entity's display name.
	Name *string `json:"name,omitempty" url:"name,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *Aliases) GetAlternateIDs() []*AlternateID {
	if a == nil {
		return nil
	}
	return a.AlternateIDs
}

func (a *Aliases) GetName() *string {
	if a == nil {
		return nil
	}
	return a.Name
}

func (a *Aliases) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *Aliases) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetAlternateIDs sets the AlternateIDs field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *Aliases) SetAlternateIDs(alternateIDs []*AlternateID) {
	a.AlternateIDs = alternateIDs
	a.require(aliasesFieldAlternateIDs)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *Aliases) SetName(name *string) {
	a.Name = name
	a.require(aliasesFieldName)
}

func (a *Aliases) UnmarshalJSON(data []byte) error {
	type unmarshaler Aliases
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = Aliases(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *Aliases) MarshalJSON() ([]byte, error) {
	type embed Aliases
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *Aliases) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	alternateIDFieldID   = big.NewInt(1 << 0)
	alternateIDFieldType = big.NewInt(1 << 1)
)

// An alternate id for an Entity.
type AlternateID struct {
	ID   *string          `json:"id,omitempty" url:"id,omitempty"`
	Type *AlternateIDType `json:"type,omitempty" url:"type,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AlternateID) GetID() *string {
	if a == nil {
		return nil
	}
	return a.ID
}

func (a *AlternateID) GetType() *AlternateIDType {
	if a == nil {
		return nil
	}
	return a.Type
}

func (a *AlternateID) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AlternateID) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AlternateID) SetID(id *string) {
	a.ID = id
	a.require(alternateIDFieldID)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AlternateID) SetType(type_ *AlternateIDType) {
	a.Type = type_
	a.require(alternateIDFieldType)
}

func (a *AlternateID) UnmarshalJSON(data []byte) error {
	type unmarshaler AlternateID
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AlternateID(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AlternateID) MarshalJSON() ([]byte, error) {
	type embed AlternateID
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AlternateID) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

type AlternateIDType string

const (
	AlternateIDTypeAltIDTypeInvalid           AlternateIDType = "ALT_ID_TYPE_INVALID"
	AlternateIDTypeAltIDTypeTrackID2          AlternateIDType = "ALT_ID_TYPE_TRACK_ID_2"
	AlternateIDTypeAltIDTypeTrackID1          AlternateIDType = "ALT_ID_TYPE_TRACK_ID_1"
	AlternateIDTypeAltIDTypeSpiID             AlternateIDType = "ALT_ID_TYPE_SPI_ID"
	AlternateIDTypeAltIDTypeNitfFileTitle     AlternateIDType = "ALT_ID_TYPE_NITF_FILE_TITLE"
	AlternateIDTypeAltIDTypeTrackRepoAlertID  AlternateIDType = "ALT_ID_TYPE_TRACK_REPO_ALERT_ID"
	AlternateIDTypeAltIDTypeAssetID           AlternateIDType = "ALT_ID_TYPE_ASSET_ID"
	AlternateIDTypeAltIDTypeLink16TrackNumber AlternateIDType = "ALT_ID_TYPE_LINK16_TRACK_NUMBER"
	AlternateIDTypeAltIDTypeLink16Ju          AlternateIDType = "ALT_ID_TYPE_LINK16_JU"
	AlternateIDTypeAltIDTypeNcctMessageID     AlternateIDType = "ALT_ID_TYPE_NCCT_MESSAGE_ID"
	AlternateIDTypeAltIDTypeCallsign          AlternateIDType = "ALT_ID_TYPE_CALLSIGN"
	AlternateIDTypeAltIDTypeMmsiID            AlternateIDType = "ALT_ID_TYPE_MMSI_ID"
	AlternateIDTypeAltIDTypeVmfUrn            AlternateIDType = "ALT_ID_TYPE_VMF_URN"
	AlternateIDTypeAltIDTypeImoID             AlternateIDType = "ALT_ID_TYPE_IMO_ID"
	AlternateIDTypeAltIDTypeVmfTargetNumber   AlternateIDType = "ALT_ID_TYPE_VMF_TARGET_NUMBER"
	AlternateIDTypeAltIDTypeSerialNumber      AlternateIDType = "ALT_ID_TYPE_SERIAL_NUMBER"
	AlternateIDTypeAltIDTypeRegistrationID    AlternateIDType = "ALT_ID_TYPE_REGISTRATION_ID"
	AlternateIDTypeAltIDTypeIbsGid            AlternateIDType = "ALT_ID_TYPE_IBS_GID"
	AlternateIDTypeAltIDTypeDodaac            AlternateIDType = "ALT_ID_TYPE_DODAAC"
	AlternateIDTypeAltIDTypeUic               AlternateIDType = "ALT_ID_TYPE_UIC"
	AlternateIDTypeAltIDTypeNoradCatID        AlternateIDType = "ALT_ID_TYPE_NORAD_CAT_ID"
	AlternateIDTypeAltIDTypeUnoosaName        AlternateIDType = "ALT_ID_TYPE_UNOOSA_NAME"
	AlternateIDTypeAltIDTypeUnoosaID          AlternateIDType = "ALT_ID_TYPE_UNOOSA_ID"
)

func NewAlternateIDTypeFromString(s string) (AlternateIDType, error) {
	switch s {
	case "ALT_ID_TYPE_INVALID":
		return AlternateIDTypeAltIDTypeInvalid, nil
	case "ALT_ID_TYPE_TRACK_ID_2":
		return AlternateIDTypeAltIDTypeTrackID2, nil
	case "ALT_ID_TYPE_TRACK_ID_1":
		return AlternateIDTypeAltIDTypeTrackID1, nil
	case "ALT_ID_TYPE_SPI_ID":
		return AlternateIDTypeAltIDTypeSpiID, nil
	case "ALT_ID_TYPE_NITF_FILE_TITLE":
		return AlternateIDTypeAltIDTypeNitfFileTitle, nil
	case "ALT_ID_TYPE_TRACK_REPO_ALERT_ID":
		return AlternateIDTypeAltIDTypeTrackRepoAlertID, nil
	case "ALT_ID_TYPE_ASSET_ID":
		return AlternateIDTypeAltIDTypeAssetID, nil
	case "ALT_ID_TYPE_LINK16_TRACK_NUMBER":
		return AlternateIDTypeAltIDTypeLink16TrackNumber, nil
	case "ALT_ID_TYPE_LINK16_JU":
		return AlternateIDTypeAltIDTypeLink16Ju, nil
	case "ALT_ID_TYPE_NCCT_MESSAGE_ID":
		return AlternateIDTypeAltIDTypeNcctMessageID, nil
	case "ALT_ID_TYPE_CALLSIGN":
		return AlternateIDTypeAltIDTypeCallsign, nil
	case "ALT_ID_TYPE_MMSI_ID":
		return AlternateIDTypeAltIDTypeMmsiID, nil
	case "ALT_ID_TYPE_VMF_URN":
		return AlternateIDTypeAltIDTypeVmfUrn, nil
	case "ALT_ID_TYPE_IMO_ID":
		return AlternateIDTypeAltIDTypeImoID, nil
	case "ALT_ID_TYPE_VMF_TARGET_NUMBER":
		return AlternateIDTypeAltIDTypeVmfTargetNumber, nil
	case "ALT_ID_TYPE_SERIAL_NUMBER":
		return AlternateIDTypeAltIDTypeSerialNumber, nil
	case "ALT_ID_TYPE_REGISTRATION_ID":
		return AlternateIDTypeAltIDTypeRegistrationID, nil
	case "ALT_ID_TYPE_IBS_GID":
		return AlternateIDTypeAltIDTypeIbsGid, nil
	case "ALT_ID_TYPE_DODAAC":
		return AlternateIDTypeAltIDTypeDodaac, nil
	case "ALT_ID_TYPE_UIC":
		return AlternateIDTypeAltIDTypeUic, nil
	case "ALT_ID_TYPE_NORAD_CAT_ID":
		return AlternateIDTypeAltIDTypeNoradCatID, nil
	case "ALT_ID_TYPE_UNOOSA_NAME":
		return AlternateIDTypeAltIDTypeUnoosaName, nil
	case "ALT_ID_TYPE_UNOOSA_ID":
		return AlternateIDTypeAltIDTypeUnoosaID, nil
	}
	var t AlternateIDType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AlternateIDType) Ptr() *AlternateIDType {
	return &a
}

var (
	altitudeFieldHaeWgs84     = big.NewInt(1 << 0)
	altitudeFieldAsf          = big.NewInt(1 << 1)
	altitudeFieldBss          = big.NewInt(1 << 2)
	altitudeFieldPressureSdp  = big.NewInt(1 << 3)
	altitudeFieldPressureAmsl = big.NewInt(1 << 4)
	altitudeFieldEgm96Amsl    = big.NewInt(1 << 5)
	altitudeFieldAgl          = big.NewInt(1 << 6)
)

type Altitude struct {
	HaeWgs84     *AltitudeAboveWgs84Ellipsoid             `json:"haeWgs84,omitempty" url:"haeWgs84,omitempty"`
	Asf          *AltitudeAboveSeaFloor                   `json:"asf,omitempty" url:"asf,omitempty"`
	Bss          *AltitudeBelowSeaSurface                 `json:"bss,omitempty" url:"bss,omitempty"`
	PressureSdp  *AltitudeAboveStandardDatumPlanePressure `json:"pressureSdp,omitempty" url:"pressureSdp,omitempty"`
	PressureAmsl *AltitudeAboveMeanSeaLevelPressure       `json:"pressureAmsl,omitempty" url:"pressureAmsl,omitempty"`
	Egm96Amsl    *AltitudeAboveMeanSeaLevelEgm96          `json:"egm96Amsl,omitempty" url:"egm96Amsl,omitempty"`
	Agl          *AltitudeAboveGroundLevel                `json:"agl,omitempty" url:"agl,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *Altitude) GetHaeWgs84() *AltitudeAboveWgs84Ellipsoid {
	if a == nil {
		return nil
	}
	return a.HaeWgs84
}

func (a *Altitude) GetAsf() *AltitudeAboveSeaFloor {
	if a == nil {
		return nil
	}
	return a.Asf
}

func (a *Altitude) GetBss() *AltitudeBelowSeaSurface {
	if a == nil {
		return nil
	}
	return a.Bss
}

func (a *Altitude) GetPressureSdp() *AltitudeAboveStandardDatumPlanePressure {
	if a == nil {
		return nil
	}
	return a.PressureSdp
}

func (a *Altitude) GetPressureAmsl() *AltitudeAboveMeanSeaLevelPressure {
	if a == nil {
		return nil
	}
	return a.PressureAmsl
}

func (a *Altitude) GetEgm96Amsl() *AltitudeAboveMeanSeaLevelEgm96 {
	if a == nil {
		return nil
	}
	return a.Egm96Amsl
}

func (a *Altitude) GetAgl() *AltitudeAboveGroundLevel {
	if a == nil {
		return nil
	}
	return a.Agl
}

func (a *Altitude) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *Altitude) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetHaeWgs84 sets the HaeWgs84 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *Altitude) SetHaeWgs84(haeWgs84 *AltitudeAboveWgs84Ellipsoid) {
	a.HaeWgs84 = haeWgs84
	a.require(altitudeFieldHaeWgs84)
}

// SetAsf sets the Asf field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *Altitude) SetAsf(asf *AltitudeAboveSeaFloor) {
	a.Asf = asf
	a.require(altitudeFieldAsf)
}

// SetBss sets the Bss field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *Altitude) SetBss(bss *AltitudeBelowSeaSurface) {
	a.Bss = bss
	a.require(altitudeFieldBss)
}

// SetPressureSdp sets the PressureSdp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *Altitude) SetPressureSdp(pressureSdp *AltitudeAboveStandardDatumPlanePressure) {
	a.PressureSdp = pressureSdp
	a.require(altitudeFieldPressureSdp)
}

// SetPressureAmsl sets the PressureAmsl field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *Altitude) SetPressureAmsl(pressureAmsl *AltitudeAboveMeanSeaLevelPressure) {
	a.PressureAmsl = pressureAmsl
	a.require(altitudeFieldPressureAmsl)
}

// SetEgm96Amsl sets the Egm96Amsl field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *Altitude) SetEgm96Amsl(egm96Amsl *AltitudeAboveMeanSeaLevelEgm96) {
	a.Egm96Amsl = egm96Amsl
	a.require(altitudeFieldEgm96Amsl)
}

// SetAgl sets the Agl field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *Altitude) SetAgl(agl *AltitudeAboveGroundLevel) {
	a.Agl = agl
	a.require(altitudeFieldAgl)
}

func (a *Altitude) UnmarshalJSON(data []byte) error {
	type unmarshaler Altitude
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = Altitude(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *Altitude) MarshalJSON() ([]byte, error) {
	type embed Altitude
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *Altitude) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	altitudeAboveGroundLevelFieldProvenance  = big.NewInt(1 << 0)
	altitudeAboveGroundLevelFieldValueMeters = big.NewInt(1 << 1)
)

// Altitude as AGL (Above ground level). This is also known as absolute altitude or QFE in aviation terms.
type AltitudeAboveGroundLevel struct {
	// The provenance of the measurement.
	Provenance *AltitudeProvenance `json:"provenance,omitempty" url:"provenance,omitempty"`
	// The altitude value in meters.
	ValueMeters *float64 `json:"valueMeters,omitempty" url:"valueMeters,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AltitudeAboveGroundLevel) GetProvenance() *AltitudeProvenance {
	if a == nil {
		return nil
	}
	return a.Provenance
}

func (a *AltitudeAboveGroundLevel) GetValueMeters() *float64 {
	if a == nil {
		return nil
	}
	return a.ValueMeters
}

func (a *AltitudeAboveGroundLevel) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AltitudeAboveGroundLevel) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetProvenance sets the Provenance field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AltitudeAboveGroundLevel) SetProvenance(provenance *AltitudeProvenance) {
	a.Provenance = provenance
	a.require(altitudeAboveGroundLevelFieldProvenance)
}

// SetValueMeters sets the ValueMeters field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AltitudeAboveGroundLevel) SetValueMeters(valueMeters *float64) {
	a.ValueMeters = valueMeters
	a.require(altitudeAboveGroundLevelFieldValueMeters)
}

func (a *AltitudeAboveGroundLevel) UnmarshalJSON(data []byte) error {
	type unmarshaler AltitudeAboveGroundLevel
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AltitudeAboveGroundLevel(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AltitudeAboveGroundLevel) MarshalJSON() ([]byte, error) {
	type embed AltitudeAboveGroundLevel
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AltitudeAboveGroundLevel) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	altitudeAboveMeanSeaLevelEgm96FieldProvenance  = big.NewInt(1 << 0)
	altitudeAboveMeanSeaLevelEgm96FieldValueMeters = big.NewInt(1 << 1)
)

// The altitude relative to mean sea level represented by the EGM96 geoid. This is often calculated using a terrain
//
//	conversion of from a GNSS device.
type AltitudeAboveMeanSeaLevelEgm96 struct {
	// The provenance of the measurement.
	Provenance *AltitudeProvenance `json:"provenance,omitempty" url:"provenance,omitempty"`
	// The altitude value in meters.
	ValueMeters *float64 `json:"valueMeters,omitempty" url:"valueMeters,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AltitudeAboveMeanSeaLevelEgm96) GetProvenance() *AltitudeProvenance {
	if a == nil {
		return nil
	}
	return a.Provenance
}

func (a *AltitudeAboveMeanSeaLevelEgm96) GetValueMeters() *float64 {
	if a == nil {
		return nil
	}
	return a.ValueMeters
}

func (a *AltitudeAboveMeanSeaLevelEgm96) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AltitudeAboveMeanSeaLevelEgm96) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetProvenance sets the Provenance field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AltitudeAboveMeanSeaLevelEgm96) SetProvenance(provenance *AltitudeProvenance) {
	a.Provenance = provenance
	a.require(altitudeAboveMeanSeaLevelEgm96FieldProvenance)
}

// SetValueMeters sets the ValueMeters field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AltitudeAboveMeanSeaLevelEgm96) SetValueMeters(valueMeters *float64) {
	a.ValueMeters = valueMeters
	a.require(altitudeAboveMeanSeaLevelEgm96FieldValueMeters)
}

func (a *AltitudeAboveMeanSeaLevelEgm96) UnmarshalJSON(data []byte) error {
	type unmarshaler AltitudeAboveMeanSeaLevelEgm96
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AltitudeAboveMeanSeaLevelEgm96(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AltitudeAboveMeanSeaLevelEgm96) MarshalJSON() ([]byte, error) {
	type embed AltitudeAboveMeanSeaLevelEgm96
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AltitudeAboveMeanSeaLevelEgm96) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	altitudeAboveMeanSeaLevelPressureFieldProvenance  = big.NewInt(1 << 0)
	altitudeAboveMeanSeaLevelPressureFieldValueMeters = big.NewInt(1 << 1)
)

// The calibrated pressure altitude reading measured above MSL. This is known as QNH or true altitude in aviation
//
//	terms. This is separated from AltitudeAboveMeanSeaLevelEGM96, as the two values are not guaranteed to be the
//	same due to temperature fluctuations.
type AltitudeAboveMeanSeaLevelPressure struct {
	// The provenance of the measurement.
	Provenance *AltitudeProvenance `json:"provenance,omitempty" url:"provenance,omitempty"`
	// The altitude value in meters.
	ValueMeters *float64 `json:"valueMeters,omitempty" url:"valueMeters,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AltitudeAboveMeanSeaLevelPressure) GetProvenance() *AltitudeProvenance {
	if a == nil {
		return nil
	}
	return a.Provenance
}

func (a *AltitudeAboveMeanSeaLevelPressure) GetValueMeters() *float64 {
	if a == nil {
		return nil
	}
	return a.ValueMeters
}

func (a *AltitudeAboveMeanSeaLevelPressure) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AltitudeAboveMeanSeaLevelPressure) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetProvenance sets the Provenance field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AltitudeAboveMeanSeaLevelPressure) SetProvenance(provenance *AltitudeProvenance) {
	a.Provenance = provenance
	a.require(altitudeAboveMeanSeaLevelPressureFieldProvenance)
}

// SetValueMeters sets the ValueMeters field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AltitudeAboveMeanSeaLevelPressure) SetValueMeters(valueMeters *float64) {
	a.ValueMeters = valueMeters
	a.require(altitudeAboveMeanSeaLevelPressureFieldValueMeters)
}

func (a *AltitudeAboveMeanSeaLevelPressure) UnmarshalJSON(data []byte) error {
	type unmarshaler AltitudeAboveMeanSeaLevelPressure
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AltitudeAboveMeanSeaLevelPressure(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AltitudeAboveMeanSeaLevelPressure) MarshalJSON() ([]byte, error) {
	type embed AltitudeAboveMeanSeaLevelPressure
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AltitudeAboveMeanSeaLevelPressure) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	altitudeAboveSeaFloorFieldProvenance  = big.NewInt(1 << 0)
	altitudeAboveSeaFloorFieldValueMeters = big.NewInt(1 << 1)
)

// The altitude above the sea floor, generally measured with a sonar.
type AltitudeAboveSeaFloor struct {
	// The provenance of the measurement.
	Provenance *AltitudeProvenance `json:"provenance,omitempty" url:"provenance,omitempty"`
	// The altitude value in meters.
	ValueMeters *float64 `json:"valueMeters,omitempty" url:"valueMeters,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AltitudeAboveSeaFloor) GetProvenance() *AltitudeProvenance {
	if a == nil {
		return nil
	}
	return a.Provenance
}

func (a *AltitudeAboveSeaFloor) GetValueMeters() *float64 {
	if a == nil {
		return nil
	}
	return a.ValueMeters
}

func (a *AltitudeAboveSeaFloor) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AltitudeAboveSeaFloor) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetProvenance sets the Provenance field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AltitudeAboveSeaFloor) SetProvenance(provenance *AltitudeProvenance) {
	a.Provenance = provenance
	a.require(altitudeAboveSeaFloorFieldProvenance)
}

// SetValueMeters sets the ValueMeters field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AltitudeAboveSeaFloor) SetValueMeters(valueMeters *float64) {
	a.ValueMeters = valueMeters
	a.require(altitudeAboveSeaFloorFieldValueMeters)
}

func (a *AltitudeAboveSeaFloor) UnmarshalJSON(data []byte) error {
	type unmarshaler AltitudeAboveSeaFloor
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AltitudeAboveSeaFloor(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AltitudeAboveSeaFloor) MarshalJSON() ([]byte, error) {
	type embed AltitudeAboveSeaFloor
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AltitudeAboveSeaFloor) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	altitudeAboveStandardDatumPlanePressureFieldProvenance  = big.NewInt(1 << 0)
	altitudeAboveStandardDatumPlanePressureFieldValueMeters = big.NewInt(1 << 1)
)

// The altitude reading measured above the standard datum plane (29.92 inHg or 1013.2 hPA). This is also known as
//
//	pressure altitude or QNE in aviation terms. This altitude should be used when flying at high altitudes and
//	above the transition level (18,000 in the USA and Canada), ensuring the use of a common reference altitude.
type AltitudeAboveStandardDatumPlanePressure struct {
	// The provenance of the measurement.
	Provenance *AltitudeProvenance `json:"provenance,omitempty" url:"provenance,omitempty"`
	// The altitude value in meters.
	ValueMeters *float64 `json:"valueMeters,omitempty" url:"valueMeters,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AltitudeAboveStandardDatumPlanePressure) GetProvenance() *AltitudeProvenance {
	if a == nil {
		return nil
	}
	return a.Provenance
}

func (a *AltitudeAboveStandardDatumPlanePressure) GetValueMeters() *float64 {
	if a == nil {
		return nil
	}
	return a.ValueMeters
}

func (a *AltitudeAboveStandardDatumPlanePressure) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AltitudeAboveStandardDatumPlanePressure) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetProvenance sets the Provenance field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AltitudeAboveStandardDatumPlanePressure) SetProvenance(provenance *AltitudeProvenance) {
	a.Provenance = provenance
	a.require(altitudeAboveStandardDatumPlanePressureFieldProvenance)
}

// SetValueMeters sets the ValueMeters field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AltitudeAboveStandardDatumPlanePressure) SetValueMeters(valueMeters *float64) {
	a.ValueMeters = valueMeters
	a.require(altitudeAboveStandardDatumPlanePressureFieldValueMeters)
}

func (a *AltitudeAboveStandardDatumPlanePressure) UnmarshalJSON(data []byte) error {
	type unmarshaler AltitudeAboveStandardDatumPlanePressure
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AltitudeAboveStandardDatumPlanePressure(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AltitudeAboveStandardDatumPlanePressure) MarshalJSON() ([]byte, error) {
	type embed AltitudeAboveStandardDatumPlanePressure
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AltitudeAboveStandardDatumPlanePressure) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	altitudeAboveWgs84EllipsoidFieldProvenance  = big.NewInt(1 << 0)
	altitudeAboveWgs84EllipsoidFieldValueMeters = big.NewInt(1 << 1)
)

// Altitude above the WGS84 defined ellipsoid. Often measured with a GNSS sensor.
type AltitudeAboveWgs84Ellipsoid struct {
	// The provenance of the measurement.
	Provenance *AltitudeProvenance `json:"provenance,omitempty" url:"provenance,omitempty"`
	// The altitude value in meters.
	ValueMeters *float64 `json:"valueMeters,omitempty" url:"valueMeters,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AltitudeAboveWgs84Ellipsoid) GetProvenance() *AltitudeProvenance {
	if a == nil {
		return nil
	}
	return a.Provenance
}

func (a *AltitudeAboveWgs84Ellipsoid) GetValueMeters() *float64 {
	if a == nil {
		return nil
	}
	return a.ValueMeters
}

func (a *AltitudeAboveWgs84Ellipsoid) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AltitudeAboveWgs84Ellipsoid) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetProvenance sets the Provenance field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AltitudeAboveWgs84Ellipsoid) SetProvenance(provenance *AltitudeProvenance) {
	a.Provenance = provenance
	a.require(altitudeAboveWgs84EllipsoidFieldProvenance)
}

// SetValueMeters sets the ValueMeters field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AltitudeAboveWgs84Ellipsoid) SetValueMeters(valueMeters *float64) {
	a.ValueMeters = valueMeters
	a.require(altitudeAboveWgs84EllipsoidFieldValueMeters)
}

func (a *AltitudeAboveWgs84Ellipsoid) UnmarshalJSON(data []byte) error {
	type unmarshaler AltitudeAboveWgs84Ellipsoid
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AltitudeAboveWgs84Ellipsoid(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AltitudeAboveWgs84Ellipsoid) MarshalJSON() ([]byte, error) {
	type embed AltitudeAboveWgs84Ellipsoid
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AltitudeAboveWgs84Ellipsoid) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	altitudeBelowSeaSurfaceFieldProvenance  = big.NewInt(1 << 0)
	altitudeBelowSeaSurfaceFieldValueMeters = big.NewInt(1 << 1)
)

// The altitude below sea surface, generally measured with a pressure depth sensor.
type AltitudeBelowSeaSurface struct {
	// The provenance of the measurement.
	Provenance *AltitudeProvenance `json:"provenance,omitempty" url:"provenance,omitempty"`
	// The altitude value in meters.
	ValueMeters *float64 `json:"valueMeters,omitempty" url:"valueMeters,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AltitudeBelowSeaSurface) GetProvenance() *AltitudeProvenance {
	if a == nil {
		return nil
	}
	return a.Provenance
}

func (a *AltitudeBelowSeaSurface) GetValueMeters() *float64 {
	if a == nil {
		return nil
	}
	return a.ValueMeters
}

func (a *AltitudeBelowSeaSurface) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AltitudeBelowSeaSurface) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetProvenance sets the Provenance field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AltitudeBelowSeaSurface) SetProvenance(provenance *AltitudeProvenance) {
	a.Provenance = provenance
	a.require(altitudeBelowSeaSurfaceFieldProvenance)
}

// SetValueMeters sets the ValueMeters field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AltitudeBelowSeaSurface) SetValueMeters(valueMeters *float64) {
	a.ValueMeters = valueMeters
	a.require(altitudeBelowSeaSurfaceFieldValueMeters)
}

func (a *AltitudeBelowSeaSurface) UnmarshalJSON(data []byte) error {
	type unmarshaler AltitudeBelowSeaSurface
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AltitudeBelowSeaSurface(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AltitudeBelowSeaSurface) MarshalJSON() ([]byte, error) {
	type embed AltitudeBelowSeaSurface
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AltitudeBelowSeaSurface) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	altitudeProvenanceFieldSourceType = big.NewInt(1 << 0)
)

type AltitudeProvenance struct {
	SourceType *AltitudeProvenanceSourceType `json:"sourceType,omitempty" url:"sourceType,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AltitudeProvenance) GetSourceType() *AltitudeProvenanceSourceType {
	if a == nil {
		return nil
	}
	return a.SourceType
}

func (a *AltitudeProvenance) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AltitudeProvenance) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetSourceType sets the SourceType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AltitudeProvenance) SetSourceType(sourceType *AltitudeProvenanceSourceType) {
	a.SourceType = sourceType
	a.require(altitudeProvenanceFieldSourceType)
}

func (a *AltitudeProvenance) UnmarshalJSON(data []byte) error {
	type unmarshaler AltitudeProvenance
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AltitudeProvenance(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AltitudeProvenance) MarshalJSON() ([]byte, error) {
	type embed AltitudeProvenance
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AltitudeProvenance) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

type AltitudeProvenanceSourceType string

const (
	AltitudeProvenanceSourceTypeAltitudeProvenanceTypeInvalid           AltitudeProvenanceSourceType = "ALTITUDE_PROVENANCE_TYPE_INVALID"
	AltitudeProvenanceSourceTypeAltitudeProvenanceTypeRadarAltimeter    AltitudeProvenanceSourceType = "ALTITUDE_PROVENANCE_TYPE_RADAR_ALTIMETER"
	AltitudeProvenanceSourceTypeAltitudeProvenanceTypeLaserAltimeter    AltitudeProvenanceSourceType = "ALTITUDE_PROVENANCE_TYPE_LASER_ALTIMETER"
	AltitudeProvenanceSourceTypeAltitudeProvenanceTypeBarometer         AltitudeProvenanceSourceType = "ALTITUDE_PROVENANCE_TYPE_BAROMETER"
	AltitudeProvenanceSourceTypeAltitudeProvenanceTypeTerrainConversion AltitudeProvenanceSourceType = "ALTITUDE_PROVENANCE_TYPE_TERRAIN_CONVERSION"
	AltitudeProvenanceSourceTypeAltitudeProvenanceTypeGnss              AltitudeProvenanceSourceType = "ALTITUDE_PROVENANCE_TYPE_GNSS"
	AltitudeProvenanceSourceTypeAltitudeProvenanceTypeSonar             AltitudeProvenanceSourceType = "ALTITUDE_PROVENANCE_TYPE_SONAR"
	AltitudeProvenanceSourceTypeAltitudeProvenanceTypeUserInput         AltitudeProvenanceSourceType = "ALTITUDE_PROVENANCE_TYPE_USER_INPUT"
	AltitudeProvenanceSourceTypeAltitudeProvenanceTypeIns               AltitudeProvenanceSourceType = "ALTITUDE_PROVENANCE_TYPE_INS"
)

func NewAltitudeProvenanceSourceTypeFromString(s string) (AltitudeProvenanceSourceType, error) {
	switch s {
	case "ALTITUDE_PROVENANCE_TYPE_INVALID":
		return AltitudeProvenanceSourceTypeAltitudeProvenanceTypeInvalid, nil
	case "ALTITUDE_PROVENANCE_TYPE_RADAR_ALTIMETER":
		return AltitudeProvenanceSourceTypeAltitudeProvenanceTypeRadarAltimeter, nil
	case "ALTITUDE_PROVENANCE_TYPE_LASER_ALTIMETER":
		return AltitudeProvenanceSourceTypeAltitudeProvenanceTypeLaserAltimeter, nil
	case "ALTITUDE_PROVENANCE_TYPE_BAROMETER":
		return AltitudeProvenanceSourceTypeAltitudeProvenanceTypeBarometer, nil
	case "ALTITUDE_PROVENANCE_TYPE_TERRAIN_CONVERSION":
		return AltitudeProvenanceSourceTypeAltitudeProvenanceTypeTerrainConversion, nil
	case "ALTITUDE_PROVENANCE_TYPE_GNSS":
		return AltitudeProvenanceSourceTypeAltitudeProvenanceTypeGnss, nil
	case "ALTITUDE_PROVENANCE_TYPE_SONAR":
		return AltitudeProvenanceSourceTypeAltitudeProvenanceTypeSonar, nil
	case "ALTITUDE_PROVENANCE_TYPE_USER_INPUT":
		return AltitudeProvenanceSourceTypeAltitudeProvenanceTypeUserInput, nil
	case "ALTITUDE_PROVENANCE_TYPE_INS":
		return AltitudeProvenanceSourceTypeAltitudeProvenanceTypeIns, nil
	}
	var t AltitudeProvenanceSourceType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AltitudeProvenanceSourceType) Ptr() *AltitudeProvenanceSourceType {
	return &a
}

var (
	angleOfArrivalFieldRelativePose                   = big.NewInt(1 << 0)
	angleOfArrivalFieldBearingElevationCovarianceRad2 = big.NewInt(1 << 1)
)

// The direction from which the signal is received
type AngleOfArrival struct {
	// Origin (LLA) and attitude (relative to ENU) of a ray pointing towards the detection. The attitude represents a
	//
	//	forward-left-up (FLU) frame where the x-axis (1, 0, 0) is pointing towards the target.
	RelativePose *Pose `json:"relativePose,omitempty" url:"relativePose,omitempty"`
	// Bearing/elevation covariance matrix where bearing is defined in radians CCW+ about the z-axis from the x-axis of FLU frame
	//
	//	and elevation is positive down from the FL/XY plane.
	//	mxx = bearing variance in rad^2
	//	mxy = bearing/elevation covariance in rad^2
	//	myy = elevation variance in rad^2
	BearingElevationCovarianceRad2 *TMat2 `json:"bearingElevationCovarianceRad2,omitempty" url:"bearingElevationCovarianceRad2,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AngleOfArrival) GetRelativePose() *Pose {
	if a == nil {
		return nil
	}
	return a.RelativePose
}

func (a *AngleOfArrival) GetBearingElevationCovarianceRad2() *TMat2 {
	if a == nil {
		return nil
	}
	return a.BearingElevationCovarianceRad2
}

func (a *AngleOfArrival) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AngleOfArrival) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetRelativePose sets the RelativePose field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AngleOfArrival) SetRelativePose(relativePose *Pose) {
	a.RelativePose = relativePose
	a.require(angleOfArrivalFieldRelativePose)
}

// SetBearingElevationCovarianceRad2 sets the BearingElevationCovarianceRad2 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AngleOfArrival) SetBearingElevationCovarianceRad2(bearingElevationCovarianceRad2 *TMat2) {
	a.BearingElevationCovarianceRad2 = bearingElevationCovarianceRad2
	a.require(angleOfArrivalFieldBearingElevationCovarianceRad2)
}

func (a *AngleOfArrival) UnmarshalJSON(data []byte) error {
	type unmarshaler AngleOfArrival
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AngleOfArrival(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AngleOfArrival) MarshalJSON() ([]byte, error) {
	type embed AngleOfArrival
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AngleOfArrival) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	badRequestErrorBodyFieldError            = big.NewInt(1 << 0)
	badRequestErrorBodyFieldErrorDescription = big.NewInt(1 << 1)
)

type BadRequestErrorBody struct {
	Error            string  `json:"error" url:"error"`
	ErrorDescription *string `json:"error_description,omitempty" url:"error_description,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (b *BadRequestErrorBody) GetError() string {
	if b == nil {
		return ""
	}
	return b.Error
}

func (b *BadRequestErrorBody) GetErrorDescription() *string {
	if b == nil {
		return nil
	}
	return b.ErrorDescription
}

func (b *BadRequestErrorBody) GetExtraProperties() map[string]interface{} {
	if b == nil {
		return nil
	}
	return b.extraProperties
}

func (b *BadRequestErrorBody) require(field *big.Int) {
	next := new(big.Int)
	if b.explicitFields != nil {
		next.Set(b.explicitFields)
	}
	next.Or(next, field)
	b.explicitFields = next
}

// SetError sets the Error field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *BadRequestErrorBody) SetError(error_ string) {
	b.Error = error_
	b.require(badRequestErrorBodyFieldError)
}

// SetErrorDescription sets the ErrorDescription field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *BadRequestErrorBody) SetErrorDescription(errorDescription *string) {
	b.ErrorDescription = errorDescription
	b.require(badRequestErrorBodyFieldErrorDescription)
}

func (b *BadRequestErrorBody) UnmarshalJSON(data []byte) error {
	type unmarshaler BadRequestErrorBody
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*b = BadRequestErrorBody(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *b)
	if err != nil {
		return err
	}
	b.extraProperties = extraProperties
	b.rawJSON = json.RawMessage(data)
	return nil
}

func (b *BadRequestErrorBody) MarshalJSON() ([]byte, error) {
	type embed BadRequestErrorBody
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, b.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (b *BadRequestErrorBody) String() string {
	if b == nil {
		return "<nil>"
	}
	if len(b.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(b.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(b); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", b)
}

var (
	bandwidthFieldBandwidthHz = big.NewInt(1 << 0)
)

// Describes the bandwidth of a signal
type Bandwidth struct {
	BandwidthHz *float64 `json:"bandwidthHz,omitempty" url:"bandwidthHz,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (b *Bandwidth) GetBandwidthHz() *float64 {
	if b == nil {
		return nil
	}
	return b.BandwidthHz
}

func (b *Bandwidth) GetExtraProperties() map[string]interface{} {
	if b == nil {
		return nil
	}
	return b.extraProperties
}

func (b *Bandwidth) require(field *big.Int) {
	next := new(big.Int)
	if b.explicitFields != nil {
		next.Set(b.explicitFields)
	}
	next.Or(next, field)
	b.explicitFields = next
}

// SetBandwidthHz sets the BandwidthHz field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *Bandwidth) SetBandwidthHz(bandwidthHz *float64) {
	b.BandwidthHz = bandwidthHz
	b.require(bandwidthFieldBandwidthHz)
}

func (b *Bandwidth) UnmarshalJSON(data []byte) error {
	type unmarshaler Bandwidth
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*b = Bandwidth(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *b)
	if err != nil {
		return err
	}
	b.extraProperties = extraProperties
	b.rawJSON = json.RawMessage(data)
	return nil
}

func (b *Bandwidth) MarshalJSON() ([]byte, error) {
	type embed Bandwidth
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, b.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (b *Bandwidth) String() string {
	if b == nil {
		return "<nil>"
	}
	if len(b.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(b.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(b); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", b)
}

var (
	bandwidthRangeFieldMinimumBandwidth = big.NewInt(1 << 0)
	bandwidthRangeFieldMaximumBandwidth = big.NewInt(1 << 1)
)

// A component that describes the min and max bandwidths of a sensor
type BandwidthRange struct {
	MinimumBandwidth *Bandwidth `json:"minimumBandwidth,omitempty" url:"minimumBandwidth,omitempty"`
	MaximumBandwidth *Bandwidth `json:"maximumBandwidth,omitempty" url:"maximumBandwidth,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (b *BandwidthRange) GetMinimumBandwidth() *Bandwidth {
	if b == nil {
		return nil
	}
	return b.MinimumBandwidth
}

func (b *BandwidthRange) GetMaximumBandwidth() *Bandwidth {
	if b == nil {
		return nil
	}
	return b.MaximumBandwidth
}

func (b *BandwidthRange) GetExtraProperties() map[string]interface{} {
	if b == nil {
		return nil
	}
	return b.extraProperties
}

func (b *BandwidthRange) require(field *big.Int) {
	next := new(big.Int)
	if b.explicitFields != nil {
		next.Set(b.explicitFields)
	}
	next.Or(next, field)
	b.explicitFields = next
}

// SetMinimumBandwidth sets the MinimumBandwidth field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *BandwidthRange) SetMinimumBandwidth(minimumBandwidth *Bandwidth) {
	b.MinimumBandwidth = minimumBandwidth
	b.require(bandwidthRangeFieldMinimumBandwidth)
}

// SetMaximumBandwidth sets the MaximumBandwidth field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *BandwidthRange) SetMaximumBandwidth(maximumBandwidth *Bandwidth) {
	b.MaximumBandwidth = maximumBandwidth
	b.require(bandwidthRangeFieldMaximumBandwidth)
}

func (b *BandwidthRange) UnmarshalJSON(data []byte) error {
	type unmarshaler BandwidthRange
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*b = BandwidthRange(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *b)
	if err != nil {
		return err
	}
	b.extraProperties = extraProperties
	b.rawJSON = json.RawMessage(data)
	return nil
}

func (b *BandwidthRange) MarshalJSON() ([]byte, error) {
	type embed BandwidthRange
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, b.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (b *BandwidthRange) String() string {
	if b == nil {
		return "<nil>"
	}
	if len(b.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(b.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(b); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", b)
}

var (
	cameraConfigurationFieldZoomPercentage = big.NewInt(1 << 0)
)

// Camera zoom state for a camera sensor. Unset means the entity does not report zoom.
type CameraConfiguration struct {
	// Percentage of the camera's zoom range, 0-100. 0 is fully zoomed out, 100 fully zoomed in.
	ZoomPercentage *float64 `json:"zoomPercentage,omitempty" url:"zoomPercentage,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CameraConfiguration) GetZoomPercentage() *float64 {
	if c == nil {
		return nil
	}
	return c.ZoomPercentage
}

func (c *CameraConfiguration) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CameraConfiguration) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetZoomPercentage sets the ZoomPercentage field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CameraConfiguration) SetZoomPercentage(zoomPercentage *float64) {
	c.ZoomPercentage = zoomPercentage
	c.require(cameraConfigurationFieldZoomPercentage)
}

func (c *CameraConfiguration) UnmarshalJSON(data []byte) error {
	type unmarshaler CameraConfiguration
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CameraConfiguration(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CameraConfiguration) MarshalJSON() ([]byte, error) {
	type embed CameraConfiguration
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CameraConfiguration) String() string {
	if c == nil {
		return "<nil>"
	}
	if len(c.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(c.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(c); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", c)
}

var (
	classificationFieldDefault = big.NewInt(1 << 0)
	classificationFieldFields  = big.NewInt(1 << 1)
)

// A component that describes an entity's security classification levels.
type Classification struct {
	// The default classification information which should be assumed to apply to everything in
	//
	//	the entity unless a specific field level classification is present.
	Default *ClassificationInformation `json:"default,omitempty" url:"default,omitempty"`
	// The set of individual field classification information which should always precedence
	//
	//	over the default classification information.
	Fields []*FieldClassificationInformation `json:"fields,omitempty" url:"fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *Classification) GetDefault() *ClassificationInformation {
	if c == nil {
		return nil
	}
	return c.Default
}

func (c *Classification) GetFields() []*FieldClassificationInformation {
	if c == nil {
		return nil
	}
	return c.Fields
}

func (c *Classification) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *Classification) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetDefault sets the Default field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Classification) SetDefault(default_ *ClassificationInformation) {
	c.Default = default_
	c.require(classificationFieldDefault)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Classification) SetFields(fields []*FieldClassificationInformation) {
	c.Fields = fields
	c.require(classificationFieldFields)
}

func (c *Classification) UnmarshalJSON(data []byte) error {
	type unmarshaler Classification
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = Classification(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *Classification) MarshalJSON() ([]byte, error) {
	type embed Classification
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *Classification) String() string {
	if c == nil {
		return "<nil>"
	}
	if len(c.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(c.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(c); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", c)
}

var (
	classificationInformationFieldLevel   = big.NewInt(1 << 0)
	classificationInformationFieldCaveats = big.NewInt(1 << 1)
)

// Represents all of the necessary information required to generate a summarized
//
//	classification marking.
//
//	> example: A summarized classification marking of "TOPSECRET//NOFORN//FISA"
//	           would be defined as: { "level": 5, "caveats": [ "NOFORN, "FISA" ] }
type ClassificationInformation struct {
	// Classification level to be applied to the information in question.
	Level *ClassificationInformationLevel `json:"level,omitempty" url:"level,omitempty"`
	// Caveats that may further restrict how the information can be disseminated.
	Caveats []string `json:"caveats,omitempty" url:"caveats,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *ClassificationInformation) GetLevel() *ClassificationInformationLevel {
	if c == nil {
		return nil
	}
	return c.Level
}

func (c *ClassificationInformation) GetCaveats() []string {
	if c == nil {
		return nil
	}
	return c.Caveats
}

func (c *ClassificationInformation) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *ClassificationInformation) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetLevel sets the Level field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClassificationInformation) SetLevel(level *ClassificationInformationLevel) {
	c.Level = level
	c.require(classificationInformationFieldLevel)
}

// SetCaveats sets the Caveats field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClassificationInformation) SetCaveats(caveats []string) {
	c.Caveats = caveats
	c.require(classificationInformationFieldCaveats)
}

func (c *ClassificationInformation) UnmarshalJSON(data []byte) error {
	type unmarshaler ClassificationInformation
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = ClassificationInformation(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *ClassificationInformation) MarshalJSON() ([]byte, error) {
	type embed ClassificationInformation
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *ClassificationInformation) String() string {
	if c == nil {
		return "<nil>"
	}
	if len(c.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(c.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(c); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", c)
}

// Classification level to be applied to the information in question.
type ClassificationInformationLevel string

const (
	ClassificationInformationLevelClassificationLevelsInvalid                ClassificationInformationLevel = "CLASSIFICATION_LEVELS_INVALID"
	ClassificationInformationLevelClassificationLevelsUnclassified           ClassificationInformationLevel = "CLASSIFICATION_LEVELS_UNCLASSIFIED"
	ClassificationInformationLevelClassificationLevelsControlledUnclassified ClassificationInformationLevel = "CLASSIFICATION_LEVELS_CONTROLLED_UNCLASSIFIED"
	ClassificationInformationLevelClassificationLevelsConfidential           ClassificationInformationLevel = "CLASSIFICATION_LEVELS_CONFIDENTIAL"
	ClassificationInformationLevelClassificationLevelsSecret                 ClassificationInformationLevel = "CLASSIFICATION_LEVELS_SECRET"
	ClassificationInformationLevelClassificationLevelsTopSecret              ClassificationInformationLevel = "CLASSIFICATION_LEVELS_TOP_SECRET"
)

func NewClassificationInformationLevelFromString(s string) (ClassificationInformationLevel, error) {
	switch s {
	case "CLASSIFICATION_LEVELS_INVALID":
		return ClassificationInformationLevelClassificationLevelsInvalid, nil
	case "CLASSIFICATION_LEVELS_UNCLASSIFIED":
		return ClassificationInformationLevelClassificationLevelsUnclassified, nil
	case "CLASSIFICATION_LEVELS_CONTROLLED_UNCLASSIFIED":
		return ClassificationInformationLevelClassificationLevelsControlledUnclassified, nil
	case "CLASSIFICATION_LEVELS_CONFIDENTIAL":
		return ClassificationInformationLevelClassificationLevelsConfidential, nil
	case "CLASSIFICATION_LEVELS_SECRET":
		return ClassificationInformationLevelClassificationLevelsSecret, nil
	case "CLASSIFICATION_LEVELS_TOP_SECRET":
		return ClassificationInformationLevelClassificationLevelsTopSecret, nil
	}
	var t ClassificationInformationLevel
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c ClassificationInformationLevel) Ptr() *ClassificationInformationLevel {
	return &c
}

var (
	colorFieldRed   = big.NewInt(1 << 0)
	colorFieldGreen = big.NewInt(1 << 1)
	colorFieldBlue  = big.NewInt(1 << 2)
	colorFieldAlpha = big.NewInt(1 << 3)
)

type Color struct {
	// The amount of red in the color as a value in the interval [0, 255].
	Red *float64 `json:"red,omitempty" url:"red,omitempty"`
	// The amount of green in the color as a value in the interval [0, 255].
	Green *float64 `json:"green,omitempty" url:"green,omitempty"`
	// The amount of blue in the color as a value in the interval [0, 255].
	Blue *float64 `json:"blue,omitempty" url:"blue,omitempty"`
	// The fraction of this color that should be applied to the pixel. That is,
	//
	//	the final pixel color is defined by the equation:
	//
	//	`pixel color = alpha * (this color) + (1.0 - alpha) * (background color)`
	//
	//	This means that a value of 1.0 corresponds to a solid color, whereas
	//	a value of 0.0 corresponds to a completely transparent color. This
	//	uses a wrapper message rather than a simple float scalar so that it is
	//	possible to distinguish between a default value and the value being unset.
	//	If omitted, this color object is rendered as a solid color
	//	(as if the alpha value had been explicitly given a value of 1.0).
	Alpha *float64 `json:"alpha,omitempty" url:"alpha,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *Color) GetRed() *float64 {
	if c == nil {
		return nil
	}
	return c.Red
}

func (c *Color) GetGreen() *float64 {
	if c == nil {
		return nil
	}
	return c.Green
}

func (c *Color) GetBlue() *float64 {
	if c == nil {
		return nil
	}
	return c.Blue
}

func (c *Color) GetAlpha() *float64 {
	if c == nil {
		return nil
	}
	return c.Alpha
}

func (c *Color) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *Color) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetRed sets the Red field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Color) SetRed(red *float64) {
	c.Red = red
	c.require(colorFieldRed)
}

// SetGreen sets the Green field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Color) SetGreen(green *float64) {
	c.Green = green
	c.require(colorFieldGreen)
}

// SetBlue sets the Blue field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Color) SetBlue(blue *float64) {
	c.Blue = blue
	c.require(colorFieldBlue)
}

// SetAlpha sets the Alpha field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Color) SetAlpha(alpha *float64) {
	c.Alpha = alpha
	c.require(colorFieldAlpha)
}

func (c *Color) UnmarshalJSON(data []byte) error {
	type unmarshaler Color
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = Color(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *Color) MarshalJSON() ([]byte, error) {
	type embed Color
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *Color) String() string {
	if c == nil {
		return "<nil>"
	}
	if len(c.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(c.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(c); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", c)
}

var (
	componentHealthFieldID         = big.NewInt(1 << 0)
	componentHealthFieldName       = big.NewInt(1 << 1)
	componentHealthFieldHealth     = big.NewInt(1 << 2)
	componentHealthFieldMessages   = big.NewInt(1 << 3)
	componentHealthFieldUpdateTime = big.NewInt(1 << 4)
)

// Health of an individual component.
type ComponentHealth struct {
	// Consistent internal ID for this component.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// Display name for this component.
	Name *string `json:"name,omitempty" url:"name,omitempty"`
	// Health for this component.
	Health *ComponentHealthHealth `json:"health,omitempty" url:"health,omitempty"`
	// Human-readable describing the component state. These messages should be understandable by end users.
	Messages []*ComponentMessage `json:"messages,omitempty" url:"messages,omitempty"`
	// The last update time for this specific component.
	//
	//	If this timestamp is unset, the data is assumed to be most recent
	UpdateTime *time.Time `json:"updateTime,omitempty" url:"updateTime,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *ComponentHealth) GetID() *string {
	if c == nil {
		return nil
	}
	return c.ID
}

func (c *ComponentHealth) GetName() *string {
	if c == nil {
		return nil
	}
	return c.Name
}

func (c *ComponentHealth) GetHealth() *ComponentHealthHealth {
	if c == nil {
		return nil
	}
	return c.Health
}

func (c *ComponentHealth) GetMessages() []*ComponentMessage {
	if c == nil {
		return nil
	}
	return c.Messages
}

func (c *ComponentHealth) GetUpdateTime() *time.Time {
	if c == nil {
		return nil
	}
	return c.UpdateTime
}

func (c *ComponentHealth) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *ComponentHealth) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ComponentHealth) SetID(id *string) {
	c.ID = id
	c.require(componentHealthFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ComponentHealth) SetName(name *string) {
	c.Name = name
	c.require(componentHealthFieldName)
}

// SetHealth sets the Health field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ComponentHealth) SetHealth(health *ComponentHealthHealth) {
	c.Health = health
	c.require(componentHealthFieldHealth)
}

// SetMessages sets the Messages field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ComponentHealth) SetMessages(messages []*ComponentMessage) {
	c.Messages = messages
	c.require(componentHealthFieldMessages)
}

// SetUpdateTime sets the UpdateTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ComponentHealth) SetUpdateTime(updateTime *time.Time) {
	c.UpdateTime = updateTime
	c.require(componentHealthFieldUpdateTime)
}

func (c *ComponentHealth) UnmarshalJSON(data []byte) error {
	type embed ComponentHealth
	var unmarshaler = struct {
		embed
		UpdateTime *internal.DateTime `json:"updateTime,omitempty"`
	}{
		embed: embed(*c),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*c = ComponentHealth(unmarshaler.embed)
	c.UpdateTime = unmarshaler.UpdateTime.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *ComponentHealth) MarshalJSON() ([]byte, error) {
	type embed ComponentHealth
	var marshaler = struct {
		embed
		UpdateTime *internal.DateTime `json:"updateTime,omitempty"`
	}{
		embed:      embed(*c),
		UpdateTime: internal.NewOptionalDateTime(c.UpdateTime),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *ComponentHealth) String() string {
	if c == nil {
		return "<nil>"
	}
	if len(c.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(c.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(c); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", c)
}

// Health for this component.
type ComponentHealthHealth string

const (
	ComponentHealthHealthHealthStatusInvalid  ComponentHealthHealth = "HEALTH_STATUS_INVALID"
	ComponentHealthHealthHealthStatusHealthy  ComponentHealthHealth = "HEALTH_STATUS_HEALTHY"
	ComponentHealthHealthHealthStatusWarn     ComponentHealthHealth = "HEALTH_STATUS_WARN"
	ComponentHealthHealthHealthStatusFail     ComponentHealthHealth = "HEALTH_STATUS_FAIL"
	ComponentHealthHealthHealthStatusOffline  ComponentHealthHealth = "HEALTH_STATUS_OFFLINE"
	ComponentHealthHealthHealthStatusNotReady ComponentHealthHealth = "HEALTH_STATUS_NOT_READY"
)

func NewComponentHealthHealthFromString(s string) (ComponentHealthHealth, error) {
	switch s {
	case "HEALTH_STATUS_INVALID":
		return ComponentHealthHealthHealthStatusInvalid, nil
	case "HEALTH_STATUS_HEALTHY":
		return ComponentHealthHealthHealthStatusHealthy, nil
	case "HEALTH_STATUS_WARN":
		return ComponentHealthHealthHealthStatusWarn, nil
	case "HEALTH_STATUS_FAIL":
		return ComponentHealthHealthHealthStatusFail, nil
	case "HEALTH_STATUS_OFFLINE":
		return ComponentHealthHealthHealthStatusOffline, nil
	case "HEALTH_STATUS_NOT_READY":
		return ComponentHealthHealthHealthStatusNotReady, nil
	}
	var t ComponentHealthHealth
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c ComponentHealthHealth) Ptr() *ComponentHealthHealth {
	return &c
}

var (
	componentMessageFieldStatus  = big.NewInt(1 << 0)
	componentMessageFieldMessage = big.NewInt(1 << 1)
)

// A message describing the component's health status.
type ComponentMessage struct {
	// The status associated with this message.
	Status *ComponentMessageStatus `json:"status,omitempty" url:"status,omitempty"`
	// The human-readable content of the message.
	Message *string `json:"message,omitempty" url:"message,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *ComponentMessage) GetStatus() *ComponentMessageStatus {
	if c == nil {
		return nil
	}
	return c.Status
}

func (c *ComponentMessage) GetMessage() *string {
	if c == nil {
		return nil
	}
	return c.Message
}

func (c *ComponentMessage) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *ComponentMessage) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ComponentMessage) SetStatus(status *ComponentMessageStatus) {
	c.Status = status
	c.require(componentMessageFieldStatus)
}

// SetMessage sets the Message field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ComponentMessage) SetMessage(message *string) {
	c.Message = message
	c.require(componentMessageFieldMessage)
}

func (c *ComponentMessage) UnmarshalJSON(data []byte) error {
	type unmarshaler ComponentMessage
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = ComponentMessage(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *ComponentMessage) MarshalJSON() ([]byte, error) {
	type embed ComponentMessage
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *ComponentMessage) String() string {
	if c == nil {
		return "<nil>"
	}
	if len(c.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(c.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(c); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", c)
}

// The status associated with this message.
type ComponentMessageStatus string

const (
	ComponentMessageStatusHealthStatusInvalid  ComponentMessageStatus = "HEALTH_STATUS_INVALID"
	ComponentMessageStatusHealthStatusHealthy  ComponentMessageStatus = "HEALTH_STATUS_HEALTHY"
	ComponentMessageStatusHealthStatusWarn     ComponentMessageStatus = "HEALTH_STATUS_WARN"
	ComponentMessageStatusHealthStatusFail     ComponentMessageStatus = "HEALTH_STATUS_FAIL"
	ComponentMessageStatusHealthStatusOffline  ComponentMessageStatus = "HEALTH_STATUS_OFFLINE"
	ComponentMessageStatusHealthStatusNotReady ComponentMessageStatus = "HEALTH_STATUS_NOT_READY"
)

func NewComponentMessageStatusFromString(s string) (ComponentMessageStatus, error) {
	switch s {
	case "HEALTH_STATUS_INVALID":
		return ComponentMessageStatusHealthStatusInvalid, nil
	case "HEALTH_STATUS_HEALTHY":
		return ComponentMessageStatusHealthStatusHealthy, nil
	case "HEALTH_STATUS_WARN":
		return ComponentMessageStatusHealthStatusWarn, nil
	case "HEALTH_STATUS_FAIL":
		return ComponentMessageStatusHealthStatusFail, nil
	case "HEALTH_STATUS_OFFLINE":
		return ComponentMessageStatusHealthStatusOffline, nil
	case "HEALTH_STATUS_NOT_READY":
		return ComponentMessageStatusHealthStatusNotReady, nil
	}
	var t ComponentMessageStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c ComponentMessageStatus) Ptr() *ComponentMessageStatus {
	return &c
}

var (
	controlAreaDetailsFieldType = big.NewInt(1 << 0)
)

// Determines the type of control area being represented by the geo-entity,
//
//	in which an asset can, or cannot, operate.
type ControlAreaDetails struct {
	Type *ControlAreaDetailsType `json:"type,omitempty" url:"type,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *ControlAreaDetails) GetType() *ControlAreaDetailsType {
	if c == nil {
		return nil
	}
	return c.Type
}

func (c *ControlAreaDetails) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *ControlAreaDetails) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ControlAreaDetails) SetType(type_ *ControlAreaDetailsType) {
	c.Type = type_
	c.require(controlAreaDetailsFieldType)
}

func (c *ControlAreaDetails) UnmarshalJSON(data []byte) error {
	type unmarshaler ControlAreaDetails
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = ControlAreaDetails(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *ControlAreaDetails) MarshalJSON() ([]byte, error) {
	type embed ControlAreaDetails
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *ControlAreaDetails) String() string {
	if c == nil {
		return "<nil>"
	}
	if len(c.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(c.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(c); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", c)
}

type ControlAreaDetailsType string

const (
	ControlAreaDetailsTypeControlAreaTypeInvalid     ControlAreaDetailsType = "CONTROL_AREA_TYPE_INVALID"
	ControlAreaDetailsTypeControlAreaTypeKeepInZone  ControlAreaDetailsType = "CONTROL_AREA_TYPE_KEEP_IN_ZONE"
	ControlAreaDetailsTypeControlAreaTypeKeepOutZone ControlAreaDetailsType = "CONTROL_AREA_TYPE_KEEP_OUT_ZONE"
	ControlAreaDetailsTypeControlAreaTypeDitchZone   ControlAreaDetailsType = "CONTROL_AREA_TYPE_DITCH_ZONE"
	ControlAreaDetailsTypeControlAreaTypeLoiterZone  ControlAreaDetailsType = "CONTROL_AREA_TYPE_LOITER_ZONE"
)

func NewControlAreaDetailsTypeFromString(s string) (ControlAreaDetailsType, error) {
	switch s {
	case "CONTROL_AREA_TYPE_INVALID":
		return ControlAreaDetailsTypeControlAreaTypeInvalid, nil
	case "CONTROL_AREA_TYPE_KEEP_IN_ZONE":
		return ControlAreaDetailsTypeControlAreaTypeKeepInZone, nil
	case "CONTROL_AREA_TYPE_KEEP_OUT_ZONE":
		return ControlAreaDetailsTypeControlAreaTypeKeepOutZone, nil
	case "CONTROL_AREA_TYPE_DITCH_ZONE":
		return ControlAreaDetailsTypeControlAreaTypeDitchZone, nil
	case "CONTROL_AREA_TYPE_LOITER_ZONE":
		return ControlAreaDetailsTypeControlAreaTypeLoiterZone, nil
	}
	var t ControlAreaDetailsType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c ControlAreaDetailsType) Ptr() *ControlAreaDetailsType {
	return &c
}

var (
	correlationFieldPrimary       = big.NewInt(1 << 0)
	correlationFieldSecondary     = big.NewInt(1 << 1)
	correlationFieldMembership    = big.NewInt(1 << 2)
	correlationFieldDecorrelation = big.NewInt(1 << 3)
)

// Available for Entities that are a correlated (N to 1) set of entities. This will be present on
//
//	each entity in the set.
type Correlation struct {
	// This entity is the primary of a correlation meaning that it serves as the representative
	//
	//	entity of the correlation set.
	Primary *PrimaryCorrelation `json:"primary,omitempty" url:"primary,omitempty"`
	// This entity is a secondary of a correlation meaning that it will be represented by the
	//
	//	primary of the correlation set.
	Secondary *SecondaryCorrelation `json:"secondary,omitempty" url:"secondary,omitempty"`
	// If present, this entity is a part of a correlation set.
	Membership *CorrelationMembership `json:"membership,omitempty" url:"membership,omitempty"`
	// If present, this entity was explicitly decorrelated from one or more entities.
	//
	//	An entity can be both correlated and decorrelated as long as they are disjoint sets.
	//	An example would be if a user in the UI decides that two tracks are not actually the
	//	same despite an automatic correlator having correlated them. The user would then
	//	decorrelate the two tracks and this decorrelation would be preserved preventing the
	//	correlator from re-correlating them at a later time.
	Decorrelation *Decorrelation `json:"decorrelation,omitempty" url:"decorrelation,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *Correlation) GetPrimary() *PrimaryCorrelation {
	if c == nil {
		return nil
	}
	return c.Primary
}

func (c *Correlation) GetSecondary() *SecondaryCorrelation {
	if c == nil {
		return nil
	}
	return c.Secondary
}

func (c *Correlation) GetMembership() *CorrelationMembership {
	if c == nil {
		return nil
	}
	return c.Membership
}

func (c *Correlation) GetDecorrelation() *Decorrelation {
	if c == nil {
		return nil
	}
	return c.Decorrelation
}

func (c *Correlation) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *Correlation) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetPrimary sets the Primary field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Correlation) SetPrimary(primary *PrimaryCorrelation) {
	c.Primary = primary
	c.require(correlationFieldPrimary)
}

// SetSecondary sets the Secondary field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Correlation) SetSecondary(secondary *SecondaryCorrelation) {
	c.Secondary = secondary
	c.require(correlationFieldSecondary)
}

// SetMembership sets the Membership field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Correlation) SetMembership(membership *CorrelationMembership) {
	c.Membership = membership
	c.require(correlationFieldMembership)
}

// SetDecorrelation sets the Decorrelation field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Correlation) SetDecorrelation(decorrelation *Decorrelation) {
	c.Decorrelation = decorrelation
	c.require(correlationFieldDecorrelation)
}

func (c *Correlation) UnmarshalJSON(data []byte) error {
	type unmarshaler Correlation
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = Correlation(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *Correlation) MarshalJSON() ([]byte, error) {
	type embed Correlation
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *Correlation) String() string {
	if c == nil {
		return "<nil>"
	}
	if len(c.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(c.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(c); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", c)
}

var (
	correlationMembershipFieldCorrelationSetID = big.NewInt(1 << 0)
	correlationMembershipFieldPrimary          = big.NewInt(1 << 1)
	correlationMembershipFieldNonPrimary       = big.NewInt(1 << 2)
	correlationMembershipFieldMetadata         = big.NewInt(1 << 3)
)

type CorrelationMembership struct {
	// The ID of the correlation set this entity belongs to.
	CorrelationSetID *string `json:"correlationSetId,omitempty" url:"correlationSetId,omitempty"`
	// This entity is the primary of a correlation set meaning that it serves as the representative
	//
	//	entity of the correlation set.
	Primary *PrimaryMembership `json:"primary,omitempty" url:"primary,omitempty"`
	// This entity is not the primary of the correlation set. Note that there may not
	//
	//	be a primary at all.
	NonPrimary *NonPrimaryMembership `json:"nonPrimary,omitempty" url:"nonPrimary,omitempty"`
	// Additional metadata on this correlation.
	Metadata *CorrelationMetadata `json:"metadata,omitempty" url:"metadata,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CorrelationMembership) GetCorrelationSetID() *string {
	if c == nil {
		return nil
	}
	return c.CorrelationSetID
}

func (c *CorrelationMembership) GetPrimary() *PrimaryMembership {
	if c == nil {
		return nil
	}
	return c.Primary
}

func (c *CorrelationMembership) GetNonPrimary() *NonPrimaryMembership {
	if c == nil {
		return nil
	}
	return c.NonPrimary
}

func (c *CorrelationMembership) GetMetadata() *CorrelationMetadata {
	if c == nil {
		return nil
	}
	return c.Metadata
}

func (c *CorrelationMembership) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CorrelationMembership) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCorrelationSetID sets the CorrelationSetID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CorrelationMembership) SetCorrelationSetID(correlationSetID *string) {
	c.CorrelationSetID = correlationSetID
	c.require(correlationMembershipFieldCorrelationSetID)
}

// SetPrimary sets the Primary field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CorrelationMembership) SetPrimary(primary *PrimaryMembership) {
	c.Primary = primary
	c.require(correlationMembershipFieldPrimary)
}

// SetNonPrimary sets the NonPrimary field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CorrelationMembership) SetNonPrimary(nonPrimary *NonPrimaryMembership) {
	c.NonPrimary = nonPrimary
	c.require(correlationMembershipFieldNonPrimary)
}

// SetMetadata sets the Metadata field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CorrelationMembership) SetMetadata(metadata *CorrelationMetadata) {
	c.Metadata = metadata
	c.require(correlationMembershipFieldMetadata)
}

func (c *CorrelationMembership) UnmarshalJSON(data []byte) error {
	type unmarshaler CorrelationMembership
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CorrelationMembership(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CorrelationMembership) MarshalJSON() ([]byte, error) {
	type embed CorrelationMembership
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CorrelationMembership) String() string {
	if c == nil {
		return "<nil>"
	}
	if len(c.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(c.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(c); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", c)
}

var (
	correlationMetadataFieldProvenance      = big.NewInt(1 << 0)
	correlationMetadataFieldReplicationMode = big.NewInt(1 << 1)
	correlationMetadataFieldType            = big.NewInt(1 << 2)
)

type CorrelationMetadata struct {
	// Who or what added this entity to the (de)correlation.
	Provenance *Provenance `json:"provenance,omitempty" url:"provenance,omitempty"`
	// Indicates how the correlation will be distributed. Because a correlation is composed of
	//
	//	multiple secondaries, each of which may have been correlated with different replication
	//	modes, the distribution of the correlation is composed of distributions of the individual
	//	entities within the correlation set.
	//	For example, if there are two secondary entities A and B correlated against a primary C,
	//	with A having been correlated globally and B having been correlated locally, then the
	//	correlation set that is distributed globally than what is known locally in the node.
	ReplicationMode *CorrelationMetadataReplicationMode `json:"replicationMode,omitempty" url:"replicationMode,omitempty"`
	// What type of (de)correlation was this entity added with.
	Type *CorrelationMetadataType `json:"type,omitempty" url:"type,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CorrelationMetadata) GetProvenance() *Provenance {
	if c == nil {
		return nil
	}
	return c.Provenance
}

func (c *CorrelationMetadata) GetReplicationMode() *CorrelationMetadataReplicationMode {
	if c == nil {
		return nil
	}
	return c.ReplicationMode
}

func (c *CorrelationMetadata) GetType() *CorrelationMetadataType {
	if c == nil {
		return nil
	}
	return c.Type
}

func (c *CorrelationMetadata) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CorrelationMetadata) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetProvenance sets the Provenance field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CorrelationMetadata) SetProvenance(provenance *Provenance) {
	c.Provenance = provenance
	c.require(correlationMetadataFieldProvenance)
}

// SetReplicationMode sets the ReplicationMode field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CorrelationMetadata) SetReplicationMode(replicationMode *CorrelationMetadataReplicationMode) {
	c.ReplicationMode = replicationMode
	c.require(correlationMetadataFieldReplicationMode)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CorrelationMetadata) SetType(type_ *CorrelationMetadataType) {
	c.Type = type_
	c.require(correlationMetadataFieldType)
}

func (c *CorrelationMetadata) UnmarshalJSON(data []byte) error {
	type unmarshaler CorrelationMetadata
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CorrelationMetadata(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CorrelationMetadata) MarshalJSON() ([]byte, error) {
	type embed CorrelationMetadata
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CorrelationMetadata) String() string {
	if c == nil {
		return "<nil>"
	}
	if len(c.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(c.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(c); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", c)
}

// Indicates how the correlation will be distributed. Because a correlation is composed of
//
//	multiple secondaries, each of which may have been correlated with different replication
//	modes, the distribution of the correlation is composed of distributions of the individual
//	entities within the correlation set.
//	For example, if there are two secondary entities A and B correlated against a primary C,
//	with A having been correlated globally and B having been correlated locally, then the
//	correlation set that is distributed globally than what is known locally in the node.
type CorrelationMetadataReplicationMode string

const (
	CorrelationMetadataReplicationModeCorrelationReplicationModeInvalid CorrelationMetadataReplicationMode = "CORRELATION_REPLICATION_MODE_INVALID"
	CorrelationMetadataReplicationModeCorrelationReplicationModeLocal   CorrelationMetadataReplicationMode = "CORRELATION_REPLICATION_MODE_LOCAL"
	CorrelationMetadataReplicationModeCorrelationReplicationModeGlobal  CorrelationMetadataReplicationMode = "CORRELATION_REPLICATION_MODE_GLOBAL"
)

func NewCorrelationMetadataReplicationModeFromString(s string) (CorrelationMetadataReplicationMode, error) {
	switch s {
	case "CORRELATION_REPLICATION_MODE_INVALID":
		return CorrelationMetadataReplicationModeCorrelationReplicationModeInvalid, nil
	case "CORRELATION_REPLICATION_MODE_LOCAL":
		return CorrelationMetadataReplicationModeCorrelationReplicationModeLocal, nil
	case "CORRELATION_REPLICATION_MODE_GLOBAL":
		return CorrelationMetadataReplicationModeCorrelationReplicationModeGlobal, nil
	}
	var t CorrelationMetadataReplicationMode
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CorrelationMetadataReplicationMode) Ptr() *CorrelationMetadataReplicationMode {
	return &c
}

// What type of (de)correlation was this entity added with.
type CorrelationMetadataType string

const (
	CorrelationMetadataTypeCorrelationTypeInvalid   CorrelationMetadataType = "CORRELATION_TYPE_INVALID"
	CorrelationMetadataTypeCorrelationTypeManual    CorrelationMetadataType = "CORRELATION_TYPE_MANUAL"
	CorrelationMetadataTypeCorrelationTypeAutomated CorrelationMetadataType = "CORRELATION_TYPE_AUTOMATED"
)

func NewCorrelationMetadataTypeFromString(s string) (CorrelationMetadataType, error) {
	switch s {
	case "CORRELATION_TYPE_INVALID":
		return CorrelationMetadataTypeCorrelationTypeInvalid, nil
	case "CORRELATION_TYPE_MANUAL":
		return CorrelationMetadataTypeCorrelationTypeManual, nil
	case "CORRELATION_TYPE_AUTOMATED":
		return CorrelationMetadataTypeCorrelationTypeAutomated, nil
	}
	var t CorrelationMetadataType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CorrelationMetadataType) Ptr() *CorrelationMetadataType {
	return &c
}

var (
	cronWindowFieldCronExpression = big.NewInt(1 << 0)
	cronWindowFieldDurationMillis = big.NewInt(1 << 1)
)

type CronWindow struct {
	// in UTC, describes when and at what cadence this window starts, in the quartz flavor of cron
	//
	//	examples:
	//	   This schedule is begins at 7:00:00am UTC everyday between Monday and Friday
	//	       0 0 7 ? * MON-FRI *
	//	   This schedule begins every 5 minutes starting at 12:00:00pm UTC until 8:00:00pm UTC everyday
	//	       0 0/5 12-20 * * ? *
	//	   This schedule begins at 12:00:00pm UTC on March 2nd 2023
	//	       0 0 12 2 3 ? 2023
	CronExpression *string `json:"cronExpression,omitempty" url:"cronExpression,omitempty"`
	// describes the duration
	DurationMillis *string `json:"durationMillis,omitempty" url:"durationMillis,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CronWindow) GetCronExpression() *string {
	if c == nil {
		return nil
	}
	return c.CronExpression
}

func (c *CronWindow) GetDurationMillis() *string {
	if c == nil {
		return nil
	}
	return c.DurationMillis
}

func (c *CronWindow) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CronWindow) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCronExpression sets the CronExpression field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CronWindow) SetCronExpression(cronExpression *string) {
	c.CronExpression = cronExpression
	c.require(cronWindowFieldCronExpression)
}

// SetDurationMillis sets the DurationMillis field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CronWindow) SetDurationMillis(durationMillis *string) {
	c.DurationMillis = durationMillis
	c.require(cronWindowFieldDurationMillis)
}

func (c *CronWindow) UnmarshalJSON(data []byte) error {
	type unmarshaler CronWindow
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CronWindow(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CronWindow) MarshalJSON() ([]byte, error) {
	type embed CronWindow
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CronWindow) String() string {
	if c == nil {
		return "<nil>"
	}
	if len(c.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(c.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(c); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", c)
}

var (
	decorrelatedAllFieldMetadata = big.NewInt(1 << 0)
)

type DecorrelatedAll struct {
	// Metadata about the decorrelation.
	Metadata *CorrelationMetadata `json:"metadata,omitempty" url:"metadata,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (d *DecorrelatedAll) GetMetadata() *CorrelationMetadata {
	if d == nil {
		return nil
	}
	return d.Metadata
}

func (d *DecorrelatedAll) GetExtraProperties() map[string]interface{} {
	if d == nil {
		return nil
	}
	return d.extraProperties
}

func (d *DecorrelatedAll) require(field *big.Int) {
	next := new(big.Int)
	if d.explicitFields != nil {
		next.Set(d.explicitFields)
	}
	next.Or(next, field)
	d.explicitFields = next
}

// SetMetadata sets the Metadata field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (d *DecorrelatedAll) SetMetadata(metadata *CorrelationMetadata) {
	d.Metadata = metadata
	d.require(decorrelatedAllFieldMetadata)
}

func (d *DecorrelatedAll) UnmarshalJSON(data []byte) error {
	type unmarshaler DecorrelatedAll
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*d = DecorrelatedAll(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *d)
	if err != nil {
		return err
	}
	d.extraProperties = extraProperties
	d.rawJSON = json.RawMessage(data)
	return nil
}

func (d *DecorrelatedAll) MarshalJSON() ([]byte, error) {
	type embed DecorrelatedAll
	var marshaler = struct {
		embed
	}{
		embed: embed(*d),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, d.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (d *DecorrelatedAll) String() string {
	if d == nil {
		return "<nil>"
	}
	if len(d.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(d.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(d); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", d)
}

var (
	decorrelatedSingleFieldEntityID = big.NewInt(1 << 0)
	decorrelatedSingleFieldMetadata = big.NewInt(1 << 1)
)

type DecorrelatedSingle struct {
	// The entity that was decorrelated against.
	EntityID *string `json:"entityId,omitempty" url:"entityId,omitempty"`
	// Metadata about the decorrelation.
	Metadata *CorrelationMetadata `json:"metadata,omitempty" url:"metadata,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (d *DecorrelatedSingle) GetEntityID() *string {
	if d == nil {
		return nil
	}
	return d.EntityID
}

func (d *DecorrelatedSingle) GetMetadata() *CorrelationMetadata {
	if d == nil {
		return nil
	}
	return d.Metadata
}

func (d *DecorrelatedSingle) GetExtraProperties() map[string]interface{} {
	if d == nil {
		return nil
	}
	return d.extraProperties
}

func (d *DecorrelatedSingle) require(field *big.Int) {
	next := new(big.Int)
	if d.explicitFields != nil {
		next.Set(d.explicitFields)
	}
	next.Or(next, field)
	d.explicitFields = next
}

// SetEntityID sets the EntityID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (d *DecorrelatedSingle) SetEntityID(entityID *string) {
	d.EntityID = entityID
	d.require(decorrelatedSingleFieldEntityID)
}

// SetMetadata sets the Metadata field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (d *DecorrelatedSingle) SetMetadata(metadata *CorrelationMetadata) {
	d.Metadata = metadata
	d.require(decorrelatedSingleFieldMetadata)
}

func (d *DecorrelatedSingle) UnmarshalJSON(data []byte) error {
	type unmarshaler DecorrelatedSingle
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*d = DecorrelatedSingle(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *d)
	if err != nil {
		return err
	}
	d.extraProperties = extraProperties
	d.rawJSON = json.RawMessage(data)
	return nil
}

func (d *DecorrelatedSingle) MarshalJSON() ([]byte, error) {
	type embed DecorrelatedSingle
	var marshaler = struct {
		embed
	}{
		embed: embed(*d),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, d.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (d *DecorrelatedSingle) String() string {
	if d == nil {
		return "<nil>"
	}
	if len(d.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(d.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(d); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", d)
}

var (
	decorrelationFieldAll                  = big.NewInt(1 << 0)
	decorrelationFieldDecorrelatedEntities = big.NewInt(1 << 1)
)

type Decorrelation struct {
	// This will be specified if this entity was decorrelated against all other entities.
	All *DecorrelatedAll `json:"all,omitempty" url:"all,omitempty"`
	// A list of decorrelated entities that have been explicitly decorrelated against this entity
	//
	//	which prevents lower precedence correlations from overriding it in the future.
	//	For example, if an operator in the UI decorrelated tracks A and B, any automated
	//	correlators would be unable to correlate them since manual decorrelations have
	//	higher precedence than automatic ones. Precedence is determined by both correlation
	//	type and replication mode.
	DecorrelatedEntities []*DecorrelatedSingle `json:"decorrelatedEntities,omitempty" url:"decorrelatedEntities,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (d *Decorrelation) GetAll() *DecorrelatedAll {
	if d == nil {
		return nil
	}
	return d.All
}

func (d *Decorrelation) GetDecorrelatedEntities() []*DecorrelatedSingle {
	if d == nil {
		return nil
	}
	return d.DecorrelatedEntities
}

func (d *Decorrelation) GetExtraProperties() map[string]interface{} {
	if d == nil {
		return nil
	}
	return d.extraProperties
}

func (d *Decorrelation) require(field *big.Int) {
	next := new(big.Int)
	if d.explicitFields != nil {
		next.Set(d.explicitFields)
	}
	next.Or(next, field)
	d.explicitFields = next
}

// SetAll sets the All field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (d *Decorrelation) SetAll(all *DecorrelatedAll) {
	d.All = all
	d.require(decorrelationFieldAll)
}

// SetDecorrelatedEntities sets the DecorrelatedEntities field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (d *Decorrelation) SetDecorrelatedEntities(decorrelatedEntities []*DecorrelatedSingle) {
	d.DecorrelatedEntities = decorrelatedEntities
	d.require(decorrelationFieldDecorrelatedEntities)
}

func (d *Decorrelation) UnmarshalJSON(data []byte) error {
	type unmarshaler Decorrelation
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*d = Decorrelation(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *d)
	if err != nil {
		return err
	}
	d.extraProperties = extraProperties
	d.rawJSON = json.RawMessage(data)
	return nil
}

func (d *Decorrelation) MarshalJSON() ([]byte, error) {
	type embed Decorrelation
	var marshaler = struct {
		embed
	}{
		embed: embed(*d),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, d.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (d *Decorrelation) String() string {
	if d == nil {
		return "<nil>"
	}
	if len(d.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(d.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(d); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", d)
}

var (
	dimensionsFieldLengthM = big.NewInt(1 << 0)
)

type Dimensions struct {
	// Length of the entity in meters
	LengthM *float64 `json:"lengthM,omitempty" url:"lengthM,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (d *Dimensions) GetLengthM() *float64 {
	if d == nil {
		return nil
	}
	return d.LengthM
}

func (d *Dimensions) GetExtraProperties() map[string]interface{} {
	if d == nil {
		return nil
	}
	return d.extraProperties
}

func (d *Dimensions) require(field *big.Int) {
	next := new(big.Int)
	if d.explicitFields != nil {
		next.Set(d.explicitFields)
	}
	next.Or(next, field)
	d.explicitFields = next
}

// SetLengthM sets the LengthM field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (d *Dimensions) SetLengthM(lengthM *float64) {
	d.LengthM = lengthM
	d.require(dimensionsFieldLengthM)
}

func (d *Dimensions) UnmarshalJSON(data []byte) error {
	type unmarshaler Dimensions
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*d = Dimensions(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *d)
	if err != nil {
		return err
	}
	d.extraProperties = extraProperties
	d.rawJSON = json.RawMessage(data)
	return nil
}

func (d *Dimensions) MarshalJSON() ([]byte, error) {
	type embed Dimensions
	var marshaler = struct {
		embed
	}{
		embed: embed(*d),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, d.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (d *Dimensions) String() string {
	if d == nil {
		return "<nil>"
	}
	if len(d.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(d.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(d); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", d)
}

var (
	echelonFieldArmyEchelon = big.NewInt(1 << 0)
)

// Describes a Echelon group type.  Comprised of entities which are members of the
//
//	same unit or echelon. Ex: A group of tanks within a armored company or that same company
//	as a member of a battalion.
type Echelon struct {
	ArmyEchelon *EchelonArmyEchelon `json:"armyEchelon,omitempty" url:"armyEchelon,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (e *Echelon) GetArmyEchelon() *EchelonArmyEchelon {
	if e == nil {
		return nil
	}
	return e.ArmyEchelon
}

func (e *Echelon) GetExtraProperties() map[string]interface{} {
	if e == nil {
		return nil
	}
	return e.extraProperties
}

func (e *Echelon) require(field *big.Int) {
	next := new(big.Int)
	if e.explicitFields != nil {
		next.Set(e.explicitFields)
	}
	next.Or(next, field)
	e.explicitFields = next
}

// SetArmyEchelon sets the ArmyEchelon field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Echelon) SetArmyEchelon(armyEchelon *EchelonArmyEchelon) {
	e.ArmyEchelon = armyEchelon
	e.require(echelonFieldArmyEchelon)
}

func (e *Echelon) UnmarshalJSON(data []byte) error {
	type unmarshaler Echelon
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*e = Echelon(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *e)
	if err != nil {
		return err
	}
	e.extraProperties = extraProperties
	e.rawJSON = json.RawMessage(data)
	return nil
}

func (e *Echelon) MarshalJSON() ([]byte, error) {
	type embed Echelon
	var marshaler = struct {
		embed
	}{
		embed: embed(*e),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, e.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (e *Echelon) String() string {
	if e == nil {
		return "<nil>"
	}
	if len(e.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(e.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(e); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", e)
}

type EchelonArmyEchelon string

const (
	EchelonArmyEchelonArmyEchelonInvalid   EchelonArmyEchelon = "ARMY_ECHELON_INVALID"
	EchelonArmyEchelonArmyEchelonFireTeam  EchelonArmyEchelon = "ARMY_ECHELON_FIRE_TEAM"
	EchelonArmyEchelonArmyEchelonSquad     EchelonArmyEchelon = "ARMY_ECHELON_SQUAD"
	EchelonArmyEchelonArmyEchelonPlatoon   EchelonArmyEchelon = "ARMY_ECHELON_PLATOON"
	EchelonArmyEchelonArmyEchelonCompany   EchelonArmyEchelon = "ARMY_ECHELON_COMPANY"
	EchelonArmyEchelonArmyEchelonBattalion EchelonArmyEchelon = "ARMY_ECHELON_BATTALION"
	EchelonArmyEchelonArmyEchelonRegiment  EchelonArmyEchelon = "ARMY_ECHELON_REGIMENT"
	EchelonArmyEchelonArmyEchelonBrigade   EchelonArmyEchelon = "ARMY_ECHELON_BRIGADE"
	EchelonArmyEchelonArmyEchelonDivision  EchelonArmyEchelon = "ARMY_ECHELON_DIVISION"
	EchelonArmyEchelonArmyEchelonCorps     EchelonArmyEchelon = "ARMY_ECHELON_CORPS"
	EchelonArmyEchelonArmyEchelonArmy      EchelonArmyEchelon = "ARMY_ECHELON_ARMY"
)

func NewEchelonArmyEchelonFromString(s string) (EchelonArmyEchelon, error) {
	switch s {
	case "ARMY_ECHELON_INVALID":
		return EchelonArmyEchelonArmyEchelonInvalid, nil
	case "ARMY_ECHELON_FIRE_TEAM":
		return EchelonArmyEchelonArmyEchelonFireTeam, nil
	case "ARMY_ECHELON_SQUAD":
		return EchelonArmyEchelonArmyEchelonSquad, nil
	case "ARMY_ECHELON_PLATOON":
		return EchelonArmyEchelonArmyEchelonPlatoon, nil
	case "ARMY_ECHELON_COMPANY":
		return EchelonArmyEchelonArmyEchelonCompany, nil
	case "ARMY_ECHELON_BATTALION":
		return EchelonArmyEchelonArmyEchelonBattalion, nil
	case "ARMY_ECHELON_REGIMENT":
		return EchelonArmyEchelonArmyEchelonRegiment, nil
	case "ARMY_ECHELON_BRIGADE":
		return EchelonArmyEchelonArmyEchelonBrigade, nil
	case "ARMY_ECHELON_DIVISION":
		return EchelonArmyEchelonArmyEchelonDivision, nil
	case "ARMY_ECHELON_CORPS":
		return EchelonArmyEchelonArmyEchelonCorps, nil
	case "ARMY_ECHELON_ARMY":
		return EchelonArmyEchelonArmyEchelonArmy, nil
	}
	var t EchelonArmyEchelon
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e EchelonArmyEchelon) Ptr() *EchelonArmyEchelon {
	return &e
}

var (
	emitterNotationFieldEmitterNotation = big.NewInt(1 << 0)
	emitterNotationFieldConfidence      = big.NewInt(1 << 1)
)

// A representation of a single emitter notation.
type EmitterNotation struct {
	EmitterNotation *string `json:"emitterNotation,omitempty" url:"emitterNotation,omitempty"`
	// confidence as a percentage that the emitter notation in this component is accurate
	Confidence *float64 `json:"confidence,omitempty" url:"confidence,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (e *EmitterNotation) GetEmitterNotation() *string {
	if e == nil {
		return nil
	}
	return e.EmitterNotation
}

func (e *EmitterNotation) GetConfidence() *float64 {
	if e == nil {
		return nil
	}
	return e.Confidence
}

func (e *EmitterNotation) GetExtraProperties() map[string]interface{} {
	if e == nil {
		return nil
	}
	return e.extraProperties
}

func (e *EmitterNotation) require(field *big.Int) {
	next := new(big.Int)
	if e.explicitFields != nil {
		next.Set(e.explicitFields)
	}
	next.Or(next, field)
	e.explicitFields = next
}

// SetEmitterNotation sets the EmitterNotation field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EmitterNotation) SetEmitterNotation(emitterNotation *string) {
	e.EmitterNotation = emitterNotation
	e.require(emitterNotationFieldEmitterNotation)
}

// SetConfidence sets the Confidence field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EmitterNotation) SetConfidence(confidence *float64) {
	e.Confidence = confidence
	e.require(emitterNotationFieldConfidence)
}

func (e *EmitterNotation) UnmarshalJSON(data []byte) error {
	type unmarshaler EmitterNotation
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*e = EmitterNotation(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *e)
	if err != nil {
		return err
	}
	e.extraProperties = extraProperties
	e.rawJSON = json.RawMessage(data)
	return nil
}

func (e *EmitterNotation) MarshalJSON() ([]byte, error) {
	type embed EmitterNotation
	var marshaler = struct {
		embed
	}{
		embed: embed(*e),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, e.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (e *EmitterNotation) String() string {
	if e == nil {
		return "<nil>"
	}
	if len(e.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(e.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(e); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", e)
}

var (
	entityFieldEntityID            = big.NewInt(1 << 0)
	entityFieldDescription         = big.NewInt(1 << 1)
	entityFieldIsLive              = big.NewInt(1 << 2)
	entityFieldCreatedTime         = big.NewInt(1 << 3)
	entityFieldExpiryTime          = big.NewInt(1 << 4)
	entityFieldNoExpiry            = big.NewInt(1 << 5)
	entityFieldStatus              = big.NewInt(1 << 6)
	entityFieldLocation            = big.NewInt(1 << 7)
	entityFieldLocationUncertainty = big.NewInt(1 << 8)
	entityFieldKinematics          = big.NewInt(1 << 9)
	entityFieldGeoShape            = big.NewInt(1 << 10)
	entityFieldGeoDetails          = big.NewInt(1 << 11)
	entityFieldAliases             = big.NewInt(1 << 12)
	entityFieldTracked             = big.NewInt(1 << 13)
	entityFieldCorrelation         = big.NewInt(1 << 14)
	entityFieldMilView             = big.NewInt(1 << 15)
	entityFieldOntology            = big.NewInt(1 << 16)
	entityFieldSensors             = big.NewInt(1 << 17)
	entityFieldPayloads            = big.NewInt(1 << 18)
	entityFieldPowerState          = big.NewInt(1 << 19)
	entityFieldProvenance          = big.NewInt(1 << 20)
	entityFieldOverrides           = big.NewInt(1 << 21)
	entityFieldIndicators          = big.NewInt(1 << 22)
	entityFieldTargetPriority      = big.NewInt(1 << 23)
	entityFieldSignal              = big.NewInt(1 << 24)
	entityFieldTransponderCodes    = big.NewInt(1 << 25)
	entityFieldDataClassification  = big.NewInt(1 << 26)
	entityFieldTaskCatalog         = big.NewInt(1 << 27)
	entityFieldMedia               = big.NewInt(1 << 28)
	entityFieldRelationships       = big.NewInt(1 << 29)
	entityFieldVisualDetails       = big.NewInt(1 << 30)
	entityFieldDimensions          = big.NewInt(1 << 31)
	entityFieldRouteDetails        = big.NewInt(1 << 32)
	entityFieldSchedules           = big.NewInt(1 << 33)
	entityFieldHealth              = big.NewInt(1 << 34)
	entityFieldGroupDetails        = big.NewInt(1 << 35)
	entityFieldSupplies            = big.NewInt(1 << 36)
	entityFieldOrbit               = big.NewInt(1 << 37)
	entityFieldSymbology           = big.NewInt(1 << 38)
)

// The entity object represents a single known object within the Lattice operational environment. It contains
//
//	all data associated with the entity, such as its name, ID, and other relevant components.
type Entity struct {
	// A Globally Unique Identifier (GUID) for your entity. This is a required
	//
	//	field.
	EntityID *string `json:"entityId,omitempty" url:"entityId,omitempty"`
	// A human-readable entity description that's helpful for debugging purposes and human
	//
	//	traceability. If this field is empty, the Entity Manager API generates one for you.
	Description *string `json:"description,omitempty" url:"description,omitempty"`
	// Indicates the entity is active and should have a lifecycle state of CREATE or UPDATE.
	//
	//	Set this field to true when publishing an entity.
	IsLive *bool `json:"isLive,omitempty" url:"isLive,omitempty"`
	// The time when the entity was first known to the entity producer. If this field is empty, the Entity Manager API uses the
	//
	//	current timestamp of when the entity is first received.
	//	For example, when a drone is first powered on, it might report its startup time as the created time.
	//	The timestamp doesn't change for the lifetime of an entity.
	CreatedTime *time.Time `json:"createdTime,omitempty" url:"createdTime,omitempty"`
	// Future time that expires an entity and updates the is_live flag.
	//
	//	For entities that are constantly updating, the expiry time also updates.
	//	In some cases, this may differ from is_live.
	//	Example: Entities with tasks exported to an external system must remain
	//	active even after they expire.
	//	This field is required when publishing a prepopulated entity.
	//	The expiry time must be in the future, but less than 30 days from the current time.
	ExpiryTime *time.Time `json:"expiryTime,omitempty" url:"expiryTime,omitempty"`
	// Use noExpiry only when the entity contains information that should be available to other
	//
	//	tasks or integrations beyond its immediate operational context. For example, use noExpiry
	//	for long-living geographical entities that maintain persistent relevance across multiple
	//	operations or tasks.
	NoExpiry *bool `json:"noExpiry,omitempty" url:"noExpiry,omitempty"`
	// Human-readable descriptions of what the entity is currently doing.
	Status *Status `json:"status,omitempty" url:"status,omitempty"`
	// Geospatial data related to the entity, including its position, kinematics, and orientation. Populate either
	//
	//	this field (and `location_uncertainty`) or `kinematics`, not both. Populating both can lead to conflicting or
	//	inconsistent kinematics data for the entity.
	Location *Location `json:"location,omitempty" url:"location,omitempty"`
	// Indicates uncertainty of the entity's position and kinematics.
	LocationUncertainty *LocationUncertainty `json:"locationUncertainty,omitempty" url:"locationUncertainty,omitempty"`
	// Kinematics data related to the entity to a higher degree of granularity than Location. This is preferred for Track Entities.
	//
	//	Populate either `location`/`location_uncertainty` or this field, not both.
	//	Populating both can lead to conflicting or inconsistent kinematics data for the entity.
	Kinematics *Kinematics `json:"kinematics,omitempty" url:"kinematics,omitempty"`
	// Geospatial representation of the entity, including entities that cover an area rather than a fixed point.
	GeoShape *GeoShape `json:"geoShape,omitempty" url:"geoShape,omitempty"`
	// Additional details on what the geospatial area or point represents, along with visual display details.
	GeoDetails *GeoDetails `json:"geoDetails,omitempty" url:"geoDetails,omitempty"`
	// Entity name displayed in the Lattice UI side panel. Also includes identifiers that other systems can use to reference the same entity.
	Aliases *Aliases `json:"aliases,omitempty" url:"aliases,omitempty"`
	// If this entity is tracked by another entity, this component contains data related to how it's being tracked.
	Tracked *Tracked `json:"tracked,omitempty" url:"tracked,omitempty"`
	// If this entity has been correlated or decorrelated to another one, this component contains information on the correlation or decorrelation.
	Correlation *Correlation `json:"correlation,omitempty" url:"correlation,omitempty"`
	// View of the entity.
	MilView *MilView `json:"milView,omitempty" url:"milView,omitempty"`
	// Ontology defines an entity's categorization in Lattice, and improves data retrieval and integration. Builds a standardized representation of the entity.
	Ontology *Ontology `json:"ontology,omitempty" url:"ontology,omitempty"`
	// Details an entity's available sensors.
	Sensors *Sensors `json:"sensors,omitempty" url:"sensors,omitempty"`
	// Details an entity's available payloads.
	Payloads *Payloads `json:"payloads,omitempty" url:"payloads,omitempty"`
	// Details the entity's power source.
	PowerState *PowerState `json:"powerState,omitempty" url:"powerState,omitempty"`
	// The primary data source provenance for this entity.
	Provenance *Provenance `json:"provenance,omitempty" url:"provenance,omitempty"`
	// Provenance of override data.
	Overrides *Overrides `json:"overrides,omitempty" url:"overrides,omitempty"`
	// Describes an entity's specific characteristics and the operations that can be performed on the entity.
	//
	//	For example, "simulated" informs the operator that the entity is from a simulation, and "deletable"
	//	informs the operator (and system) that the delete operation is valid against the entity.
	Indicators *Indicators `json:"indicators,omitempty" url:"indicators,omitempty"`
	// The prioritization associated with an entity, such as if it's a threat or a high-value target.
	TargetPriority *TargetPriority `json:"targetPriority,omitempty" url:"targetPriority,omitempty"`
	// Describes an entity's signal characteristics, primarily used when an entity is a signal of interest.
	Signal *Signal `json:"signal,omitempty" url:"signal,omitempty"`
	// A message describing any transponder codes associated with Mode 1, 2, 3, 4, 5, S, C interrogations. These are related to ADS-B modes.
	TransponderCodes *TransponderCodes `json:"transponderCodes,omitempty" url:"transponderCodes,omitempty"`
	// Describes an entity's security classification levels at an overall classification level and on a per
	//
	//	field level.
	DataClassification *Classification `json:"dataClassification,omitempty" url:"dataClassification,omitempty"`
	// A catalog of tasks that can be performed by an entity.
	TaskCatalog *TaskCatalog `json:"taskCatalog,omitempty" url:"taskCatalog,omitempty"`
	// Media associated with an entity, such as videos, images, or thumbnails.
	Media *Media `json:"media,omitempty" url:"media,omitempty"`
	// The relationships between this entity and other entities in the common operational picture (COP).
	Relationships *Relationships `json:"relationships,omitempty" url:"relationships,omitempty"`
	// Visual details associated with the display of an entity in the client.
	VisualDetails *VisualDetails `json:"visualDetails,omitempty" url:"visualDetails,omitempty"`
	// Physical dimensions of the entity.
	Dimensions *Dimensions `json:"dimensions,omitempty" url:"dimensions,omitempty"`
	// Additional information about an entity's route.
	RouteDetails *RouteDetails `json:"routeDetails,omitempty" url:"routeDetails,omitempty"`
	// Schedules associated with this entity.
	Schedules *Schedules `json:"schedules,omitempty" url:"schedules,omitempty"`
	// Health metrics or connection status reported by the entity.
	Health *Health `json:"health,omitempty" url:"health,omitempty"`
	// Details for the group associated with this entity.
	GroupDetails *GroupDetails `json:"groupDetails,omitempty" url:"groupDetails,omitempty"`
	// Contains relevant supply information for the entity, such as fuel.
	Supplies *Supplies `json:"supplies,omitempty" url:"supplies,omitempty"`
	// Orbit information for space objects.
	Orbit *Orbit `json:"orbit,omitempty" url:"orbit,omitempty"`
	// Symbology/iconography for the entity respecting an existing standard.
	Symbology *Symbology `json:"symbology,omitempty" url:"symbology,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (e *Entity) GetEntityID() *string {
	if e == nil {
		return nil
	}
	return e.EntityID
}

func (e *Entity) GetDescription() *string {
	if e == nil {
		return nil
	}
	return e.Description
}

func (e *Entity) GetIsLive() *bool {
	if e == nil {
		return nil
	}
	return e.IsLive
}

func (e *Entity) GetCreatedTime() *time.Time {
	if e == nil {
		return nil
	}
	return e.CreatedTime
}

func (e *Entity) GetExpiryTime() *time.Time {
	if e == nil {
		return nil
	}
	return e.ExpiryTime
}

func (e *Entity) GetNoExpiry() *bool {
	if e == nil {
		return nil
	}
	return e.NoExpiry
}

func (e *Entity) GetStatus() *Status {
	if e == nil {
		return nil
	}
	return e.Status
}

func (e *Entity) GetLocation() *Location {
	if e == nil {
		return nil
	}
	return e.Location
}

func (e *Entity) GetLocationUncertainty() *LocationUncertainty {
	if e == nil {
		return nil
	}
	return e.LocationUncertainty
}

func (e *Entity) GetKinematics() *Kinematics {
	if e == nil {
		return nil
	}
	return e.Kinematics
}

func (e *Entity) GetGeoShape() *GeoShape {
	if e == nil {
		return nil
	}
	return e.GeoShape
}

func (e *Entity) GetGeoDetails() *GeoDetails {
	if e == nil {
		return nil
	}
	return e.GeoDetails
}

func (e *Entity) GetAliases() *Aliases {
	if e == nil {
		return nil
	}
	return e.Aliases
}

func (e *Entity) GetTracked() *Tracked {
	if e == nil {
		return nil
	}
	return e.Tracked
}

func (e *Entity) GetCorrelation() *Correlation {
	if e == nil {
		return nil
	}
	return e.Correlation
}

func (e *Entity) GetMilView() *MilView {
	if e == nil {
		return nil
	}
	return e.MilView
}

func (e *Entity) GetOntology() *Ontology {
	if e == nil {
		return nil
	}
	return e.Ontology
}

func (e *Entity) GetSensors() *Sensors {
	if e == nil {
		return nil
	}
	return e.Sensors
}

func (e *Entity) GetPayloads() *Payloads {
	if e == nil {
		return nil
	}
	return e.Payloads
}

func (e *Entity) GetPowerState() *PowerState {
	if e == nil {
		return nil
	}
	return e.PowerState
}

func (e *Entity) GetProvenance() *Provenance {
	if e == nil {
		return nil
	}
	return e.Provenance
}

func (e *Entity) GetOverrides() *Overrides {
	if e == nil {
		return nil
	}
	return e.Overrides
}

func (e *Entity) GetIndicators() *Indicators {
	if e == nil {
		return nil
	}
	return e.Indicators
}

func (e *Entity) GetTargetPriority() *TargetPriority {
	if e == nil {
		return nil
	}
	return e.TargetPriority
}

func (e *Entity) GetSignal() *Signal {
	if e == nil {
		return nil
	}
	return e.Signal
}

func (e *Entity) GetTransponderCodes() *TransponderCodes {
	if e == nil {
		return nil
	}
	return e.TransponderCodes
}

func (e *Entity) GetDataClassification() *Classification {
	if e == nil {
		return nil
	}
	return e.DataClassification
}

func (e *Entity) GetTaskCatalog() *TaskCatalog {
	if e == nil {
		return nil
	}
	return e.TaskCatalog
}

func (e *Entity) GetMedia() *Media {
	if e == nil {
		return nil
	}
	return e.Media
}

func (e *Entity) GetRelationships() *Relationships {
	if e == nil {
		return nil
	}
	return e.Relationships
}

func (e *Entity) GetVisualDetails() *VisualDetails {
	if e == nil {
		return nil
	}
	return e.VisualDetails
}

func (e *Entity) GetDimensions() *Dimensions {
	if e == nil {
		return nil
	}
	return e.Dimensions
}

func (e *Entity) GetRouteDetails() *RouteDetails {
	if e == nil {
		return nil
	}
	return e.RouteDetails
}

func (e *Entity) GetSchedules() *Schedules {
	if e == nil {
		return nil
	}
	return e.Schedules
}

func (e *Entity) GetHealth() *Health {
	if e == nil {
		return nil
	}
	return e.Health
}

func (e *Entity) GetGroupDetails() *GroupDetails {
	if e == nil {
		return nil
	}
	return e.GroupDetails
}

func (e *Entity) GetSupplies() *Supplies {
	if e == nil {
		return nil
	}
	return e.Supplies
}

func (e *Entity) GetOrbit() *Orbit {
	if e == nil {
		return nil
	}
	return e.Orbit
}

func (e *Entity) GetSymbology() *Symbology {
	if e == nil {
		return nil
	}
	return e.Symbology
}

func (e *Entity) GetExtraProperties() map[string]interface{} {
	if e == nil {
		return nil
	}
	return e.extraProperties
}

func (e *Entity) require(field *big.Int) {
	next := new(big.Int)
	if e.explicitFields != nil {
		next.Set(e.explicitFields)
	}
	next.Or(next, field)
	e.explicitFields = next
}

// SetEntityID sets the EntityID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetEntityID(entityID *string) {
	e.EntityID = entityID
	e.require(entityFieldEntityID)
}

// SetDescription sets the Description field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetDescription(description *string) {
	e.Description = description
	e.require(entityFieldDescription)
}

// SetIsLive sets the IsLive field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetIsLive(isLive *bool) {
	e.IsLive = isLive
	e.require(entityFieldIsLive)
}

// SetCreatedTime sets the CreatedTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetCreatedTime(createdTime *time.Time) {
	e.CreatedTime = createdTime
	e.require(entityFieldCreatedTime)
}

// SetExpiryTime sets the ExpiryTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetExpiryTime(expiryTime *time.Time) {
	e.ExpiryTime = expiryTime
	e.require(entityFieldExpiryTime)
}

// SetNoExpiry sets the NoExpiry field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetNoExpiry(noExpiry *bool) {
	e.NoExpiry = noExpiry
	e.require(entityFieldNoExpiry)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetStatus(status *Status) {
	e.Status = status
	e.require(entityFieldStatus)
}

// SetLocation sets the Location field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetLocation(location *Location) {
	e.Location = location
	e.require(entityFieldLocation)
}

// SetLocationUncertainty sets the LocationUncertainty field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetLocationUncertainty(locationUncertainty *LocationUncertainty) {
	e.LocationUncertainty = locationUncertainty
	e.require(entityFieldLocationUncertainty)
}

// SetKinematics sets the Kinematics field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetKinematics(kinematics *Kinematics) {
	e.Kinematics = kinematics
	e.require(entityFieldKinematics)
}

// SetGeoShape sets the GeoShape field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetGeoShape(geoShape *GeoShape) {
	e.GeoShape = geoShape
	e.require(entityFieldGeoShape)
}

// SetGeoDetails sets the GeoDetails field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetGeoDetails(geoDetails *GeoDetails) {
	e.GeoDetails = geoDetails
	e.require(entityFieldGeoDetails)
}

// SetAliases sets the Aliases field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetAliases(aliases *Aliases) {
	e.Aliases = aliases
	e.require(entityFieldAliases)
}

// SetTracked sets the Tracked field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetTracked(tracked *Tracked) {
	e.Tracked = tracked
	e.require(entityFieldTracked)
}

// SetCorrelation sets the Correlation field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetCorrelation(correlation *Correlation) {
	e.Correlation = correlation
	e.require(entityFieldCorrelation)
}

// SetMilView sets the MilView field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetMilView(milView *MilView) {
	e.MilView = milView
	e.require(entityFieldMilView)
}

// SetOntology sets the Ontology field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetOntology(ontology *Ontology) {
	e.Ontology = ontology
	e.require(entityFieldOntology)
}

// SetSensors sets the Sensors field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetSensors(sensors *Sensors) {
	e.Sensors = sensors
	e.require(entityFieldSensors)
}

// SetPayloads sets the Payloads field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetPayloads(payloads *Payloads) {
	e.Payloads = payloads
	e.require(entityFieldPayloads)
}

// SetPowerState sets the PowerState field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetPowerState(powerState *PowerState) {
	e.PowerState = powerState
	e.require(entityFieldPowerState)
}

// SetProvenance sets the Provenance field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetProvenance(provenance *Provenance) {
	e.Provenance = provenance
	e.require(entityFieldProvenance)
}

// SetOverrides sets the Overrides field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetOverrides(overrides *Overrides) {
	e.Overrides = overrides
	e.require(entityFieldOverrides)
}

// SetIndicators sets the Indicators field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetIndicators(indicators *Indicators) {
	e.Indicators = indicators
	e.require(entityFieldIndicators)
}

// SetTargetPriority sets the TargetPriority field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetTargetPriority(targetPriority *TargetPriority) {
	e.TargetPriority = targetPriority
	e.require(entityFieldTargetPriority)
}

// SetSignal sets the Signal field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetSignal(signal *Signal) {
	e.Signal = signal
	e.require(entityFieldSignal)
}

// SetTransponderCodes sets the TransponderCodes field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetTransponderCodes(transponderCodes *TransponderCodes) {
	e.TransponderCodes = transponderCodes
	e.require(entityFieldTransponderCodes)
}

// SetDataClassification sets the DataClassification field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetDataClassification(dataClassification *Classification) {
	e.DataClassification = dataClassification
	e.require(entityFieldDataClassification)
}

// SetTaskCatalog sets the TaskCatalog field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetTaskCatalog(taskCatalog *TaskCatalog) {
	e.TaskCatalog = taskCatalog
	e.require(entityFieldTaskCatalog)
}

// SetMedia sets the Media field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetMedia(media *Media) {
	e.Media = media
	e.require(entityFieldMedia)
}

// SetRelationships sets the Relationships field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetRelationships(relationships *Relationships) {
	e.Relationships = relationships
	e.require(entityFieldRelationships)
}

// SetVisualDetails sets the VisualDetails field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetVisualDetails(visualDetails *VisualDetails) {
	e.VisualDetails = visualDetails
	e.require(entityFieldVisualDetails)
}

// SetDimensions sets the Dimensions field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetDimensions(dimensions *Dimensions) {
	e.Dimensions = dimensions
	e.require(entityFieldDimensions)
}

// SetRouteDetails sets the RouteDetails field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetRouteDetails(routeDetails *RouteDetails) {
	e.RouteDetails = routeDetails
	e.require(entityFieldRouteDetails)
}

// SetSchedules sets the Schedules field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetSchedules(schedules *Schedules) {
	e.Schedules = schedules
	e.require(entityFieldSchedules)
}

// SetHealth sets the Health field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetHealth(health *Health) {
	e.Health = health
	e.require(entityFieldHealth)
}

// SetGroupDetails sets the GroupDetails field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetGroupDetails(groupDetails *GroupDetails) {
	e.GroupDetails = groupDetails
	e.require(entityFieldGroupDetails)
}

// SetSupplies sets the Supplies field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetSupplies(supplies *Supplies) {
	e.Supplies = supplies
	e.require(entityFieldSupplies)
}

// SetOrbit sets the Orbit field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetOrbit(orbit *Orbit) {
	e.Orbit = orbit
	e.require(entityFieldOrbit)
}

// SetSymbology sets the Symbology field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *Entity) SetSymbology(symbology *Symbology) {
	e.Symbology = symbology
	e.require(entityFieldSymbology)
}

func (e *Entity) UnmarshalJSON(data []byte) error {
	type embed Entity
	var unmarshaler = struct {
		embed
		CreatedTime *internal.DateTime `json:"createdTime,omitempty"`
		ExpiryTime  *internal.DateTime `json:"expiryTime,omitempty"`
	}{
		embed: embed(*e),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*e = Entity(unmarshaler.embed)
	e.CreatedTime = unmarshaler.CreatedTime.TimePtr()
	e.ExpiryTime = unmarshaler.ExpiryTime.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *e)
	if err != nil {
		return err
	}
	e.extraProperties = extraProperties
	e.rawJSON = json.RawMessage(data)
	return nil
}

func (e *Entity) MarshalJSON() ([]byte, error) {
	type embed Entity
	var marshaler = struct {
		embed
		CreatedTime *internal.DateTime `json:"createdTime,omitempty"`
		ExpiryTime  *internal.DateTime `json:"expiryTime,omitempty"`
	}{
		embed:       embed(*e),
		CreatedTime: internal.NewOptionalDateTime(e.CreatedTime),
		ExpiryTime:  internal.NewOptionalDateTime(e.ExpiryTime),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, e.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (e *Entity) String() string {
	if e == nil {
		return "<nil>"
	}
	if len(e.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(e.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(e); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", e)
}

var (
	entityManagerPoseFieldPos         = big.NewInt(1 << 0)
	entityManagerPoseFieldOrientation = big.NewInt(1 << 1)
)

type EntityManagerPose struct {
	// Geospatial location defined by this Pose.
	Pos *Position `json:"pos,omitempty" url:"pos,omitempty"`
	// The quaternion to transform a point in the Pose frame to the ENU frame. The Pose frame could be Body, Turret,
	//
	//	etc and is determined by the context in which this Pose is used.
	//	The normal convention for defining orientation is to list the frames of transformation, for example
	//	att_gimbal_to_enu is the quaternion which transforms a point in the gimbal frame to the body frame, but
	//	in this case we truncate to att_enu because the Pose frame isn't defined. A potentially better name for this
	//	field would have been att_pose_to_enu.
	//
	//	Implementations of this quaternion should left multiply this quaternion to transform a point from the Pose frame
	//	to the enu frame.
	Orientation *Quaternion `json:"orientation,omitempty" url:"orientation,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (e *EntityManagerPose) GetPos() *Position {
	if e == nil {
		return nil
	}
	return e.Pos
}

func (e *EntityManagerPose) GetOrientation() *Quaternion {
	if e == nil {
		return nil
	}
	return e.Orientation
}

func (e *EntityManagerPose) GetExtraProperties() map[string]interface{} {
	if e == nil {
		return nil
	}
	return e.extraProperties
}

func (e *EntityManagerPose) require(field *big.Int) {
	next := new(big.Int)
	if e.explicitFields != nil {
		next.Set(e.explicitFields)
	}
	next.Or(next, field)
	e.explicitFields = next
}

// SetPos sets the Pos field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EntityManagerPose) SetPos(pos *Position) {
	e.Pos = pos
	e.require(entityManagerPoseFieldPos)
}

// SetOrientation sets the Orientation field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EntityManagerPose) SetOrientation(orientation *Quaternion) {
	e.Orientation = orientation
	e.require(entityManagerPoseFieldOrientation)
}

func (e *EntityManagerPose) UnmarshalJSON(data []byte) error {
	type unmarshaler EntityManagerPose
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*e = EntityManagerPose(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *e)
	if err != nil {
		return err
	}
	e.extraProperties = extraProperties
	e.rawJSON = json.RawMessage(data)
	return nil
}

func (e *EntityManagerPose) MarshalJSON() ([]byte, error) {
	type embed EntityManagerPose
	var marshaler = struct {
		embed
	}{
		embed: embed(*e),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, e.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (e *EntityManagerPose) String() string {
	if e == nil {
		return "<nil>"
	}
	if len(e.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(e.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(e); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", e)
}

var (
	entityManagerTMat3FieldMxx = big.NewInt(1 << 0)
	entityManagerTMat3FieldMxy = big.NewInt(1 << 1)
	entityManagerTMat3FieldMxz = big.NewInt(1 << 2)
	entityManagerTMat3FieldMyy = big.NewInt(1 << 3)
	entityManagerTMat3FieldMyz = big.NewInt(1 << 4)
	entityManagerTMat3FieldMzz = big.NewInt(1 << 5)
)

// Symmetric 3d matrix only representing the upper right triangle.
type EntityManagerTMat3 struct {
	Mxx *float64 `json:"mxx,omitempty" url:"mxx,omitempty"`
	Mxy *float64 `json:"mxy,omitempty" url:"mxy,omitempty"`
	Mxz *float64 `json:"mxz,omitempty" url:"mxz,omitempty"`
	Myy *float64 `json:"myy,omitempty" url:"myy,omitempty"`
	Myz *float64 `json:"myz,omitempty" url:"myz,omitempty"`
	Mzz *float64 `json:"mzz,omitempty" url:"mzz,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (e *EntityManagerTMat3) GetMxx() *float64 {
	if e == nil {
		return nil
	}
	return e.Mxx
}

func (e *EntityManagerTMat3) GetMxy() *float64 {
	if e == nil {
		return nil
	}
	return e.Mxy
}

func (e *EntityManagerTMat3) GetMxz() *float64 {
	if e == nil {
		return nil
	}
	return e.Mxz
}

func (e *EntityManagerTMat3) GetMyy() *float64 {
	if e == nil {
		return nil
	}
	return e.Myy
}

func (e *EntityManagerTMat3) GetMyz() *float64 {
	if e == nil {
		return nil
	}
	return e.Myz
}

func (e *EntityManagerTMat3) GetMzz() *float64 {
	if e == nil {
		return nil
	}
	return e.Mzz
}

func (e *EntityManagerTMat3) GetExtraProperties() map[string]interface{} {
	if e == nil {
		return nil
	}
	return e.extraProperties
}

func (e *EntityManagerTMat3) require(field *big.Int) {
	next := new(big.Int)
	if e.explicitFields != nil {
		next.Set(e.explicitFields)
	}
	next.Or(next, field)
	e.explicitFields = next
}

// SetMxx sets the Mxx field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EntityManagerTMat3) SetMxx(mxx *float64) {
	e.Mxx = mxx
	e.require(entityManagerTMat3FieldMxx)
}

// SetMxy sets the Mxy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EntityManagerTMat3) SetMxy(mxy *float64) {
	e.Mxy = mxy
	e.require(entityManagerTMat3FieldMxy)
}

// SetMxz sets the Mxz field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EntityManagerTMat3) SetMxz(mxz *float64) {
	e.Mxz = mxz
	e.require(entityManagerTMat3FieldMxz)
}

// SetMyy sets the Myy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EntityManagerTMat3) SetMyy(myy *float64) {
	e.Myy = myy
	e.require(entityManagerTMat3FieldMyy)
}

// SetMyz sets the Myz field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EntityManagerTMat3) SetMyz(myz *float64) {
	e.Myz = myz
	e.require(entityManagerTMat3FieldMyz)
}

// SetMzz sets the Mzz field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EntityManagerTMat3) SetMzz(mzz *float64) {
	e.Mzz = mzz
	e.require(entityManagerTMat3FieldMzz)
}

func (e *EntityManagerTMat3) UnmarshalJSON(data []byte) error {
	type unmarshaler EntityManagerTMat3
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*e = EntityManagerTMat3(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *e)
	if err != nil {
		return err
	}
	e.extraProperties = extraProperties
	e.rawJSON = json.RawMessage(data)
	return nil
}

func (e *EntityManagerTMat3) MarshalJSON() ([]byte, error) {
	type embed EntityManagerTMat3
	var marshaler = struct {
		embed
	}{
		embed: embed(*e),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, e.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (e *EntityManagerTMat3) String() string {
	if e == nil {
		return "<nil>"
	}
	if len(e.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(e.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(e); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", e)
}

var (
	enuFieldE = big.NewInt(1 << 0)
	enuFieldN = big.NewInt(1 << 1)
	enuFieldU = big.NewInt(1 << 2)
)

type Enu struct {
	E *float64 `json:"e,omitempty" url:"e,omitempty"`
	N *float64 `json:"n,omitempty" url:"n,omitempty"`
	U *float64 `json:"u,omitempty" url:"u,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (e *Enu) GetE() *float64 {
	if e == nil {
		return nil
	}
	return e.E
}

func (e *Enu) GetN() *float64 {
	if e == nil {
		return nil
	}
	return e.N
}

func (e *Enu) GetU() *float64 {
	if e == nil {
		return nil
	}
	return e.U
}

func (e *Enu) GetExtraProperties() map[string]interface{} {
	if e == nil {
		return nil
	}
	return e.extraProperties
}

func (e *Enu) require(field *big.Int) {
	next := new(big.Int)
	if e.explicitFields != nil {
		next.Set(e.explicitFields)
	}
	next.Or(next, field)
	e.explicitFields = next
}

// SetE sets the E field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (_SetE *Enu) SetE(e *float64) {
	_SetE.E = e
	_SetE.require(enuFieldE)
}

// SetN sets the N field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (_SetE *Enu) SetN(n *float64) {
	_SetE.N = n
	_SetE.require(enuFieldN)
}

// SetU sets the U field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (_SetE *Enu) SetU(u *float64) {
	_SetE.U = u
	_SetE.require(enuFieldU)
}

func (e *Enu) UnmarshalJSON(data []byte) error {
	type unmarshaler Enu
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*e = Enu(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *e)
	if err != nil {
		return err
	}
	e.extraProperties = extraProperties
	e.rawJSON = json.RawMessage(data)
	return nil
}

func (e *Enu) MarshalJSON() ([]byte, error) {
	type embed Enu
	var marshaler = struct {
		embed
	}{
		embed: embed(*e),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, e.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (e *Enu) String() string {
	if e == nil {
		return "<nil>"
	}
	if len(e.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(e.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(e); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", e)
}

var (
	errorEllipseFieldProbability    = big.NewInt(1 << 0)
	errorEllipseFieldSemiMajorAxisM = big.NewInt(1 << 1)
	errorEllipseFieldSemiMinorAxisM = big.NewInt(1 << 2)
	errorEllipseFieldOrientationD   = big.NewInt(1 << 3)
)

// Indicates ellipse characteristics and probability that an entity lies within the defined ellipse.
type ErrorEllipse struct {
	// Defines the probability in percentage that an entity lies within the given ellipse: 0-1.
	Probability *float64 `json:"probability,omitempty" url:"probability,omitempty"`
	// Defines the distance from the center point of the ellipse to the furthest distance on the perimeter in meters.
	SemiMajorAxisM *float64 `json:"semiMajorAxisM,omitempty" url:"semiMajorAxisM,omitempty"`
	// Defines the distance from the center point of the ellipse to the shortest distance on the perimeter in meters.
	SemiMinorAxisM *float64 `json:"semiMinorAxisM,omitempty" url:"semiMinorAxisM,omitempty"`
	// The orientation of the semi-major relative to true north in degrees from clockwise: 0-180 due to symmetry across the semi-minor axis.
	OrientationD *float64 `json:"orientationD,omitempty" url:"orientationD,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (e *ErrorEllipse) GetProbability() *float64 {
	if e == nil {
		return nil
	}
	return e.Probability
}

func (e *ErrorEllipse) GetSemiMajorAxisM() *float64 {
	if e == nil {
		return nil
	}
	return e.SemiMajorAxisM
}

func (e *ErrorEllipse) GetSemiMinorAxisM() *float64 {
	if e == nil {
		return nil
	}
	return e.SemiMinorAxisM
}

func (e *ErrorEllipse) GetOrientationD() *float64 {
	if e == nil {
		return nil
	}
	return e.OrientationD
}

func (e *ErrorEllipse) GetExtraProperties() map[string]interface{} {
	if e == nil {
		return nil
	}
	return e.extraProperties
}

func (e *ErrorEllipse) require(field *big.Int) {
	next := new(big.Int)
	if e.explicitFields != nil {
		next.Set(e.explicitFields)
	}
	next.Or(next, field)
	e.explicitFields = next
}

// SetProbability sets the Probability field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *ErrorEllipse) SetProbability(probability *float64) {
	e.Probability = probability
	e.require(errorEllipseFieldProbability)
}

// SetSemiMajorAxisM sets the SemiMajorAxisM field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *ErrorEllipse) SetSemiMajorAxisM(semiMajorAxisM *float64) {
	e.SemiMajorAxisM = semiMajorAxisM
	e.require(errorEllipseFieldSemiMajorAxisM)
}

// SetSemiMinorAxisM sets the SemiMinorAxisM field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *ErrorEllipse) SetSemiMinorAxisM(semiMinorAxisM *float64) {
	e.SemiMinorAxisM = semiMinorAxisM
	e.require(errorEllipseFieldSemiMinorAxisM)
}

// SetOrientationD sets the OrientationD field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *ErrorEllipse) SetOrientationD(orientationD *float64) {
	e.OrientationD = orientationD
	e.require(errorEllipseFieldOrientationD)
}

func (e *ErrorEllipse) UnmarshalJSON(data []byte) error {
	type unmarshaler ErrorEllipse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*e = ErrorEllipse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *e)
	if err != nil {
		return err
	}
	e.extraProperties = extraProperties
	e.rawJSON = json.RawMessage(data)
	return nil
}

func (e *ErrorEllipse) MarshalJSON() ([]byte, error) {
	type embed ErrorEllipse
	var marshaler = struct {
		embed
	}{
		embed: embed(*e),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, e.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (e *ErrorEllipse) String() string {
	if e == nil {
		return "<nil>"
	}
	if len(e.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(e.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(e); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", e)
}

var (
	fieldClassificationInformationFieldFieldPath                 = big.NewInt(1 << 0)
	fieldClassificationInformationFieldClassificationInformation = big.NewInt(1 << 1)
)

// A field specific classification information definition.
type FieldClassificationInformation struct {
	// Proto field path which is the string representation of a field.
	//
	//	> example: signal.bandwidth_hz would be bandwidth_hz in the signal component
	FieldPath *string `json:"fieldPath,omitempty" url:"fieldPath,omitempty"`
	// The information which makes up the field level classification marking.
	ClassificationInformation *ClassificationInformation `json:"classificationInformation,omitempty" url:"classificationInformation,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FieldClassificationInformation) GetFieldPath() *string {
	if f == nil {
		return nil
	}
	return f.FieldPath
}

func (f *FieldClassificationInformation) GetClassificationInformation() *ClassificationInformation {
	if f == nil {
		return nil
	}
	return f.ClassificationInformation
}

func (f *FieldClassificationInformation) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FieldClassificationInformation) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetFieldPath sets the FieldPath field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FieldClassificationInformation) SetFieldPath(fieldPath *string) {
	f.FieldPath = fieldPath
	f.require(fieldClassificationInformationFieldFieldPath)
}

// SetClassificationInformation sets the ClassificationInformation field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FieldClassificationInformation) SetClassificationInformation(classificationInformation *ClassificationInformation) {
	f.ClassificationInformation = classificationInformation
	f.require(fieldClassificationInformationFieldClassificationInformation)
}

func (f *FieldClassificationInformation) UnmarshalJSON(data []byte) error {
	type unmarshaler FieldClassificationInformation
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FieldClassificationInformation(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FieldClassificationInformation) MarshalJSON() ([]byte, error) {
	type embed FieldClassificationInformation
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FieldClassificationInformation) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

var (
	fieldOfViewFieldFovID              = big.NewInt(1 << 0)
	fieldOfViewFieldMountID            = big.NewInt(1 << 1)
	fieldOfViewFieldProjectedFrustum   = big.NewInt(1 << 2)
	fieldOfViewFieldProjectedCenterRay = big.NewInt(1 << 3)
	fieldOfViewFieldCenterRayPose      = big.NewInt(1 << 4)
	fieldOfViewFieldHorizontalFov      = big.NewInt(1 << 5)
	fieldOfViewFieldVerticalFov        = big.NewInt(1 << 6)
	fieldOfViewFieldRange              = big.NewInt(1 << 7)
	fieldOfViewFieldMode               = big.NewInt(1 << 8)
)

// Sensor Field Of View closely resembling fov.proto SensorFieldOfView.
type FieldOfView struct {
	// The Id for one instance of a FieldOfView, persisted across multiple updates to provide continuity during
	//
	//	smoothing. This is relevant for sensors where the dwell schedule is on the order of
	//	milliseconds, making multiple FOVs a requirement for proper display of search beams.
	FovID *int `json:"fovId,omitempty" url:"fovId,omitempty"`
	// The Id of the mount the sensor is on.
	MountID *string `json:"mountId,omitempty" url:"mountId,omitempty"`
	// The field of view the sensor projected onto the ground.
	ProjectedFrustum *ProjectedFrustum `json:"projectedFrustum,omitempty" url:"projectedFrustum,omitempty"`
	// Center ray of the frustum projected onto the ground.
	ProjectedCenterRay *Position `json:"projectedCenterRay,omitempty" url:"projectedCenterRay,omitempty"`
	// The origin and direction of the center ray for this sensor relative to the ENU frame. A ray which is aligned with
	//
	//	the positive X axis in the sensor frame will be transformed into the ray along the sensor direction in the ENU
	//	frame when transformed by the quaternion contained in this pose.
	CenterRayPose *EntityManagerPose `json:"centerRayPose,omitempty" url:"centerRayPose,omitempty"`
	// Horizontal field of view in radians.
	HorizontalFov *float64 `json:"horizontalFov,omitempty" url:"horizontalFov,omitempty"`
	// Vertical field of view in radians.
	VerticalFov *float64 `json:"verticalFov,omitempty" url:"verticalFov,omitempty"`
	// Sensor range in meters.
	Range *float64 `json:"range,omitempty" url:"range,omitempty"`
	// The mode that this sensor is currently in, used to display for context in the UI. Some sensors can emit multiple
	//
	//	sensor field of views with different modes, for example a radar can simultaneously search broadly and perform
	//	tighter bounded tracking.
	Mode *FieldOfViewMode `json:"mode,omitempty" url:"mode,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FieldOfView) GetFovID() *int {
	if f == nil {
		return nil
	}
	return f.FovID
}

func (f *FieldOfView) GetMountID() *string {
	if f == nil {
		return nil
	}
	return f.MountID
}

func (f *FieldOfView) GetProjectedFrustum() *ProjectedFrustum {
	if f == nil {
		return nil
	}
	return f.ProjectedFrustum
}

func (f *FieldOfView) GetProjectedCenterRay() *Position {
	if f == nil {
		return nil
	}
	return f.ProjectedCenterRay
}

func (f *FieldOfView) GetCenterRayPose() *EntityManagerPose {
	if f == nil {
		return nil
	}
	return f.CenterRayPose
}

func (f *FieldOfView) GetHorizontalFov() *float64 {
	if f == nil {
		return nil
	}
	return f.HorizontalFov
}

func (f *FieldOfView) GetVerticalFov() *float64 {
	if f == nil {
		return nil
	}
	return f.VerticalFov
}

func (f *FieldOfView) GetRange() *float64 {
	if f == nil {
		return nil
	}
	return f.Range
}

func (f *FieldOfView) GetMode() *FieldOfViewMode {
	if f == nil {
		return nil
	}
	return f.Mode
}

func (f *FieldOfView) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FieldOfView) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetFovID sets the FovID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FieldOfView) SetFovID(fovID *int) {
	f.FovID = fovID
	f.require(fieldOfViewFieldFovID)
}

// SetMountID sets the MountID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FieldOfView) SetMountID(mountID *string) {
	f.MountID = mountID
	f.require(fieldOfViewFieldMountID)
}

// SetProjectedFrustum sets the ProjectedFrustum field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FieldOfView) SetProjectedFrustum(projectedFrustum *ProjectedFrustum) {
	f.ProjectedFrustum = projectedFrustum
	f.require(fieldOfViewFieldProjectedFrustum)
}

// SetProjectedCenterRay sets the ProjectedCenterRay field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FieldOfView) SetProjectedCenterRay(projectedCenterRay *Position) {
	f.ProjectedCenterRay = projectedCenterRay
	f.require(fieldOfViewFieldProjectedCenterRay)
}

// SetCenterRayPose sets the CenterRayPose field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FieldOfView) SetCenterRayPose(centerRayPose *EntityManagerPose) {
	f.CenterRayPose = centerRayPose
	f.require(fieldOfViewFieldCenterRayPose)
}

// SetHorizontalFov sets the HorizontalFov field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FieldOfView) SetHorizontalFov(horizontalFov *float64) {
	f.HorizontalFov = horizontalFov
	f.require(fieldOfViewFieldHorizontalFov)
}

// SetVerticalFov sets the VerticalFov field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FieldOfView) SetVerticalFov(verticalFov *float64) {
	f.VerticalFov = verticalFov
	f.require(fieldOfViewFieldVerticalFov)
}

// SetRange sets the Range field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FieldOfView) SetRange(range_ *float64) {
	f.Range = range_
	f.require(fieldOfViewFieldRange)
}

// SetMode sets the Mode field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FieldOfView) SetMode(mode *FieldOfViewMode) {
	f.Mode = mode
	f.require(fieldOfViewFieldMode)
}

func (f *FieldOfView) UnmarshalJSON(data []byte) error {
	type unmarshaler FieldOfView
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FieldOfView(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FieldOfView) MarshalJSON() ([]byte, error) {
	type embed FieldOfView
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FieldOfView) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

// The mode that this sensor is currently in, used to display for context in the UI. Some sensors can emit multiple
//
//	sensor field of views with different modes, for example a radar can simultaneously search broadly and perform
//	tighter bounded tracking.
type FieldOfViewMode string

const (
	FieldOfViewModeSensorModeInvalid       FieldOfViewMode = "SENSOR_MODE_INVALID"
	FieldOfViewModeSensorModeSearch        FieldOfViewMode = "SENSOR_MODE_SEARCH"
	FieldOfViewModeSensorModeTrack         FieldOfViewMode = "SENSOR_MODE_TRACK"
	FieldOfViewModeSensorModeWeaponSupport FieldOfViewMode = "SENSOR_MODE_WEAPON_SUPPORT"
	FieldOfViewModeSensorModeAuto          FieldOfViewMode = "SENSOR_MODE_AUTO"
	FieldOfViewModeSensorModeMute          FieldOfViewMode = "SENSOR_MODE_MUTE"
)

func NewFieldOfViewModeFromString(s string) (FieldOfViewMode, error) {
	switch s {
	case "SENSOR_MODE_INVALID":
		return FieldOfViewModeSensorModeInvalid, nil
	case "SENSOR_MODE_SEARCH":
		return FieldOfViewModeSensorModeSearch, nil
	case "SENSOR_MODE_TRACK":
		return FieldOfViewModeSensorModeTrack, nil
	case "SENSOR_MODE_WEAPON_SUPPORT":
		return FieldOfViewModeSensorModeWeaponSupport, nil
	case "SENSOR_MODE_AUTO":
		return FieldOfViewModeSensorModeAuto, nil
	case "SENSOR_MODE_MUTE":
		return FieldOfViewModeSensorModeMute, nil
	}
	var t FieldOfViewMode
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (f FieldOfViewMode) Ptr() *FieldOfViewMode {
	return &f
}

// A fix of a signal. No extra fields but it is expected that location should be populated when using this report.
type Fixed struct {

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *Fixed) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *Fixed) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

func (f *Fixed) UnmarshalJSON(data []byte) error {
	type unmarshaler Fixed
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = Fixed(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *Fixed) MarshalJSON() ([]byte, error) {
	type embed Fixed
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *Fixed) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

var (
	frequencyFieldFrequencyHz = big.NewInt(1 << 0)
)

// A component for describing frequency.
type Frequency struct {
	// Indicates a frequency of a signal (Hz) with its standard deviation.
	FrequencyHz *Measurement `json:"frequencyHz,omitempty" url:"frequencyHz,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *Frequency) GetFrequencyHz() *Measurement {
	if f == nil {
		return nil
	}
	return f.FrequencyHz
}

func (f *Frequency) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *Frequency) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetFrequencyHz sets the FrequencyHz field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *Frequency) SetFrequencyHz(frequencyHz *Measurement) {
	f.FrequencyHz = frequencyHz
	f.require(frequencyFieldFrequencyHz)
}

func (f *Frequency) UnmarshalJSON(data []byte) error {
	type unmarshaler Frequency
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = Frequency(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *Frequency) MarshalJSON() ([]byte, error) {
	type embed Frequency
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *Frequency) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

var (
	frequencyRangeFieldMinimumFrequencyHz = big.NewInt(1 << 0)
	frequencyRangeFieldMaximumFrequencyHz = big.NewInt(1 << 1)
)

// A component to represent a frequency range.
type FrequencyRange struct {
	// Indicates the lowest measured frequency of a signal (Hz).
	MinimumFrequencyHz *Frequency `json:"minimumFrequencyHz,omitempty" url:"minimumFrequencyHz,omitempty"`
	// Indicates the maximum measured frequency of a signal (Hz).
	MaximumFrequencyHz *Frequency `json:"maximumFrequencyHz,omitempty" url:"maximumFrequencyHz,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FrequencyRange) GetMinimumFrequencyHz() *Frequency {
	if f == nil {
		return nil
	}
	return f.MinimumFrequencyHz
}

func (f *FrequencyRange) GetMaximumFrequencyHz() *Frequency {
	if f == nil {
		return nil
	}
	return f.MaximumFrequencyHz
}

func (f *FrequencyRange) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FrequencyRange) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetMinimumFrequencyHz sets the MinimumFrequencyHz field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FrequencyRange) SetMinimumFrequencyHz(minimumFrequencyHz *Frequency) {
	f.MinimumFrequencyHz = minimumFrequencyHz
	f.require(frequencyRangeFieldMinimumFrequencyHz)
}

// SetMaximumFrequencyHz sets the MaximumFrequencyHz field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FrequencyRange) SetMaximumFrequencyHz(maximumFrequencyHz *Frequency) {
	f.MaximumFrequencyHz = maximumFrequencyHz
	f.require(frequencyRangeFieldMaximumFrequencyHz)
}

func (f *FrequencyRange) UnmarshalJSON(data []byte) error {
	type unmarshaler FrequencyRange
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FrequencyRange(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FrequencyRange) MarshalJSON() ([]byte, error) {
	type embed FrequencyRange
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FrequencyRange) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

var (
	fuelFieldFuelID                        = big.NewInt(1 << 0)
	fuelFieldName                          = big.NewInt(1 << 1)
	fuelFieldReportedDate                  = big.NewInt(1 << 2)
	fuelFieldAmountGallons                 = big.NewInt(1 << 3)
	fuelFieldMaxAuthorizedCapacityGallons  = big.NewInt(1 << 4)
	fuelFieldOperationalRequirementGallons = big.NewInt(1 << 5)
	fuelFieldDataClassification            = big.NewInt(1 << 6)
	fuelFieldDataSource                    = big.NewInt(1 << 7)
)

// Fuel describes an entity's repository of fuels stores including current amount, operational requirements, and maximum authorized capacity
type Fuel struct {
	// Unique fuel identifier
	FuelID *string `json:"fuelId,omitempty" url:"fuelId,omitempty"`
	// Long form name of the fuel source.
	Name *string `json:"name,omitempty" url:"name,omitempty"`
	// Timestamp the information was reported
	ReportedDate *time.Time `json:"reportedDate,omitempty" url:"reportedDate,omitempty"`
	// Amount of gallons on hand
	AmountGallons *int `json:"amountGallons,omitempty" url:"amountGallons,omitempty"`
	// How much the asset is allowed to have available (in gallons)
	MaxAuthorizedCapacityGallons *int `json:"maxAuthorizedCapacityGallons,omitempty" url:"maxAuthorizedCapacityGallons,omitempty"`
	// Minimum required for operations (in gallons)
	OperationalRequirementGallons *int `json:"operationalRequirementGallons,omitempty" url:"operationalRequirementGallons,omitempty"`
	// Fuel in a single asset may have different levels of classification
	//
	//	Use case: fuel for a SECRET asset while diesel fuel may be UNCLASSIFIED
	DataClassification *Classification `json:"dataClassification,omitempty" url:"dataClassification,omitempty"`
	// Source of information
	DataSource *string `json:"dataSource,omitempty" url:"dataSource,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *Fuel) GetFuelID() *string {
	if f == nil {
		return nil
	}
	return f.FuelID
}

func (f *Fuel) GetName() *string {
	if f == nil {
		return nil
	}
	return f.Name
}

func (f *Fuel) GetReportedDate() *time.Time {
	if f == nil {
		return nil
	}
	return f.ReportedDate
}

func (f *Fuel) GetAmountGallons() *int {
	if f == nil {
		return nil
	}
	return f.AmountGallons
}

func (f *Fuel) GetMaxAuthorizedCapacityGallons() *int {
	if f == nil {
		return nil
	}
	return f.MaxAuthorizedCapacityGallons
}

func (f *Fuel) GetOperationalRequirementGallons() *int {
	if f == nil {
		return nil
	}
	return f.OperationalRequirementGallons
}

func (f *Fuel) GetDataClassification() *Classification {
	if f == nil {
		return nil
	}
	return f.DataClassification
}

func (f *Fuel) GetDataSource() *string {
	if f == nil {
		return nil
	}
	return f.DataSource
}

func (f *Fuel) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *Fuel) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetFuelID sets the FuelID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *Fuel) SetFuelID(fuelID *string) {
	f.FuelID = fuelID
	f.require(fuelFieldFuelID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *Fuel) SetName(name *string) {
	f.Name = name
	f.require(fuelFieldName)
}

// SetReportedDate sets the ReportedDate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *Fuel) SetReportedDate(reportedDate *time.Time) {
	f.ReportedDate = reportedDate
	f.require(fuelFieldReportedDate)
}

// SetAmountGallons sets the AmountGallons field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *Fuel) SetAmountGallons(amountGallons *int) {
	f.AmountGallons = amountGallons
	f.require(fuelFieldAmountGallons)
}

// SetMaxAuthorizedCapacityGallons sets the MaxAuthorizedCapacityGallons field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *Fuel) SetMaxAuthorizedCapacityGallons(maxAuthorizedCapacityGallons *int) {
	f.MaxAuthorizedCapacityGallons = maxAuthorizedCapacityGallons
	f.require(fuelFieldMaxAuthorizedCapacityGallons)
}

// SetOperationalRequirementGallons sets the OperationalRequirementGallons field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *Fuel) SetOperationalRequirementGallons(operationalRequirementGallons *int) {
	f.OperationalRequirementGallons = operationalRequirementGallons
	f.require(fuelFieldOperationalRequirementGallons)
}

// SetDataClassification sets the DataClassification field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *Fuel) SetDataClassification(dataClassification *Classification) {
	f.DataClassification = dataClassification
	f.require(fuelFieldDataClassification)
}

// SetDataSource sets the DataSource field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *Fuel) SetDataSource(dataSource *string) {
	f.DataSource = dataSource
	f.require(fuelFieldDataSource)
}

func (f *Fuel) UnmarshalJSON(data []byte) error {
	type embed Fuel
	var unmarshaler = struct {
		embed
		ReportedDate *internal.DateTime `json:"reportedDate,omitempty"`
	}{
		embed: embed(*f),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*f = Fuel(unmarshaler.embed)
	f.ReportedDate = unmarshaler.ReportedDate.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *Fuel) MarshalJSON() ([]byte, error) {
	type embed Fuel
	var marshaler = struct {
		embed
		ReportedDate *internal.DateTime `json:"reportedDate,omitempty"`
	}{
		embed:        embed(*f),
		ReportedDate: internal.NewOptionalDateTime(f.ReportedDate),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *Fuel) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

var (
	geoDetailsFieldType          = big.NewInt(1 << 0)
	geoDetailsFieldControlArea   = big.NewInt(1 << 1)
	geoDetailsFieldAcm           = big.NewInt(1 << 2)
	geoDetailsFieldVisualDetails = big.NewInt(1 << 3)
)

// A component that describes a geo-entity.
type GeoDetails struct {
	Type          *GeoDetailsType     `json:"type,omitempty" url:"type,omitempty"`
	ControlArea   *ControlAreaDetails `json:"controlArea,omitempty" url:"controlArea,omitempty"`
	Acm           *AcmDetails         `json:"acm,omitempty" url:"acm,omitempty"`
	VisualDetails *GeoVisualDetails   `json:"visualDetails,omitempty" url:"visualDetails,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GeoDetails) GetType() *GeoDetailsType {
	if g == nil {
		return nil
	}
	return g.Type
}

func (g *GeoDetails) GetControlArea() *ControlAreaDetails {
	if g == nil {
		return nil
	}
	return g.ControlArea
}

func (g *GeoDetails) GetAcm() *AcmDetails {
	if g == nil {
		return nil
	}
	return g.Acm
}

func (g *GeoDetails) GetVisualDetails() *GeoVisualDetails {
	if g == nil {
		return nil
	}
	return g.VisualDetails
}

func (g *GeoDetails) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GeoDetails) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoDetails) SetType(type_ *GeoDetailsType) {
	g.Type = type_
	g.require(geoDetailsFieldType)
}

// SetControlArea sets the ControlArea field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoDetails) SetControlArea(controlArea *ControlAreaDetails) {
	g.ControlArea = controlArea
	g.require(geoDetailsFieldControlArea)
}

// SetAcm sets the Acm field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoDetails) SetAcm(acm *AcmDetails) {
	g.Acm = acm
	g.require(geoDetailsFieldAcm)
}

// SetVisualDetails sets the VisualDetails field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoDetails) SetVisualDetails(visualDetails *GeoVisualDetails) {
	g.VisualDetails = visualDetails
	g.require(geoDetailsFieldVisualDetails)
}

func (g *GeoDetails) UnmarshalJSON(data []byte) error {
	type unmarshaler GeoDetails
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GeoDetails(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GeoDetails) MarshalJSON() ([]byte, error) {
	type embed GeoDetails
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GeoDetails) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

type GeoDetailsType string

const (
	GeoDetailsTypeGeoTypeInvalid        GeoDetailsType = "GEO_TYPE_INVALID"
	GeoDetailsTypeGeoTypeGeneral        GeoDetailsType = "GEO_TYPE_GENERAL"
	GeoDetailsTypeGeoTypeHazard         GeoDetailsType = "GEO_TYPE_HAZARD"
	GeoDetailsTypeGeoTypeEmergency      GeoDetailsType = "GEO_TYPE_EMERGENCY"
	GeoDetailsTypeGeoTypeEngagementZone GeoDetailsType = "GEO_TYPE_ENGAGEMENT_ZONE"
	GeoDetailsTypeGeoTypeControlArea    GeoDetailsType = "GEO_TYPE_CONTROL_AREA"
	GeoDetailsTypeGeoTypeBullseye       GeoDetailsType = "GEO_TYPE_BULLSEYE"
	GeoDetailsTypeGeoTypeAcm            GeoDetailsType = "GEO_TYPE_ACM"
)

func NewGeoDetailsTypeFromString(s string) (GeoDetailsType, error) {
	switch s {
	case "GEO_TYPE_INVALID":
		return GeoDetailsTypeGeoTypeInvalid, nil
	case "GEO_TYPE_GENERAL":
		return GeoDetailsTypeGeoTypeGeneral, nil
	case "GEO_TYPE_HAZARD":
		return GeoDetailsTypeGeoTypeHazard, nil
	case "GEO_TYPE_EMERGENCY":
		return GeoDetailsTypeGeoTypeEmergency, nil
	case "GEO_TYPE_ENGAGEMENT_ZONE":
		return GeoDetailsTypeGeoTypeEngagementZone, nil
	case "GEO_TYPE_CONTROL_AREA":
		return GeoDetailsTypeGeoTypeControlArea, nil
	case "GEO_TYPE_BULLSEYE":
		return GeoDetailsTypeGeoTypeBullseye, nil
	case "GEO_TYPE_ACM":
		return GeoDetailsTypeGeoTypeAcm, nil
	}
	var t GeoDetailsType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (g GeoDetailsType) Ptr() *GeoDetailsType {
	return &g
}

var (
	geoEllipseFieldSemiMajorAxisM = big.NewInt(1 << 0)
	geoEllipseFieldSemiMinorAxisM = big.NewInt(1 << 1)
	geoEllipseFieldOrientationD   = big.NewInt(1 << 2)
	geoEllipseFieldHeightM        = big.NewInt(1 << 3)
)

// An ellipse shaped geo-entity.
//
//	For a circle, the major and minor axis would be the same values.
//	This shape is NOT Geo-JSON compatible.
type GeoEllipse struct {
	// Defines the distance from the center point of the ellipse to the furthest distance on the perimeter in meters.
	SemiMajorAxisM *float64 `json:"semiMajorAxisM,omitempty" url:"semiMajorAxisM,omitempty"`
	// Defines the distance from the center point of the ellipse to the shortest distance on the perimeter in meters.
	SemiMinorAxisM *float64 `json:"semiMinorAxisM,omitempty" url:"semiMinorAxisM,omitempty"`
	// The orientation of the semi-major relative to true north in degrees from clockwise: 0-180 due to symmetry across the semi-minor axis.
	OrientationD *float64 `json:"orientationD,omitempty" url:"orientationD,omitempty"`
	// Optional height above entity position to extrude in meters. A non-zero value creates an elliptic cylinder
	HeightM *float64 `json:"heightM,omitempty" url:"heightM,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GeoEllipse) GetSemiMajorAxisM() *float64 {
	if g == nil {
		return nil
	}
	return g.SemiMajorAxisM
}

func (g *GeoEllipse) GetSemiMinorAxisM() *float64 {
	if g == nil {
		return nil
	}
	return g.SemiMinorAxisM
}

func (g *GeoEllipse) GetOrientationD() *float64 {
	if g == nil {
		return nil
	}
	return g.OrientationD
}

func (g *GeoEllipse) GetHeightM() *float64 {
	if g == nil {
		return nil
	}
	return g.HeightM
}

func (g *GeoEllipse) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GeoEllipse) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetSemiMajorAxisM sets the SemiMajorAxisM field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoEllipse) SetSemiMajorAxisM(semiMajorAxisM *float64) {
	g.SemiMajorAxisM = semiMajorAxisM
	g.require(geoEllipseFieldSemiMajorAxisM)
}

// SetSemiMinorAxisM sets the SemiMinorAxisM field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoEllipse) SetSemiMinorAxisM(semiMinorAxisM *float64) {
	g.SemiMinorAxisM = semiMinorAxisM
	g.require(geoEllipseFieldSemiMinorAxisM)
}

// SetOrientationD sets the OrientationD field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoEllipse) SetOrientationD(orientationD *float64) {
	g.OrientationD = orientationD
	g.require(geoEllipseFieldOrientationD)
}

// SetHeightM sets the HeightM field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoEllipse) SetHeightM(heightM *float64) {
	g.HeightM = heightM
	g.require(geoEllipseFieldHeightM)
}

func (g *GeoEllipse) UnmarshalJSON(data []byte) error {
	type unmarshaler GeoEllipse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GeoEllipse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GeoEllipse) MarshalJSON() ([]byte, error) {
	type embed GeoEllipse
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GeoEllipse) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

var (
	geoEllipsoidFieldForwardAxisM = big.NewInt(1 << 0)
	geoEllipsoidFieldSideAxisM    = big.NewInt(1 << 1)
	geoEllipsoidFieldUpAxisM      = big.NewInt(1 << 2)
)

// An ellipsoid shaped geo-entity.
//
//	Principal axis lengths are defined in entity body space
//	This shape is NOT Geo-JSON compatible.
type GeoEllipsoid struct {
	// Defines the distance from the center point to the surface along the forward axis
	ForwardAxisM *float64 `json:"forwardAxisM,omitempty" url:"forwardAxisM,omitempty"`
	// Defines the distance from the center point to the surface along the side axis
	SideAxisM *float64 `json:"sideAxisM,omitempty" url:"sideAxisM,omitempty"`
	// Defines the distance from the center point to the surface along the up axis
	UpAxisM *float64 `json:"upAxisM,omitempty" url:"upAxisM,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GeoEllipsoid) GetForwardAxisM() *float64 {
	if g == nil {
		return nil
	}
	return g.ForwardAxisM
}

func (g *GeoEllipsoid) GetSideAxisM() *float64 {
	if g == nil {
		return nil
	}
	return g.SideAxisM
}

func (g *GeoEllipsoid) GetUpAxisM() *float64 {
	if g == nil {
		return nil
	}
	return g.UpAxisM
}

func (g *GeoEllipsoid) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GeoEllipsoid) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetForwardAxisM sets the ForwardAxisM field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoEllipsoid) SetForwardAxisM(forwardAxisM *float64) {
	g.ForwardAxisM = forwardAxisM
	g.require(geoEllipsoidFieldForwardAxisM)
}

// SetSideAxisM sets the SideAxisM field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoEllipsoid) SetSideAxisM(sideAxisM *float64) {
	g.SideAxisM = sideAxisM
	g.require(geoEllipsoidFieldSideAxisM)
}

// SetUpAxisM sets the UpAxisM field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoEllipsoid) SetUpAxisM(upAxisM *float64) {
	g.UpAxisM = upAxisM
	g.require(geoEllipsoidFieldUpAxisM)
}

func (g *GeoEllipsoid) UnmarshalJSON(data []byte) error {
	type unmarshaler GeoEllipsoid
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GeoEllipsoid(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GeoEllipsoid) MarshalJSON() ([]byte, error) {
	type embed GeoEllipsoid
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GeoEllipsoid) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

var (
	geoLineFieldPositions = big.NewInt(1 << 0)
)

// A line shaped geo-entity.
//
//	See https://datatracker.ietf.org/doc/html/rfc7946#section-3.1.4
type GeoLine struct {
	Positions []*Position `json:"positions,omitempty" url:"positions,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GeoLine) GetPositions() []*Position {
	if g == nil {
		return nil
	}
	return g.Positions
}

func (g *GeoLine) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GeoLine) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetPositions sets the Positions field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoLine) SetPositions(positions []*Position) {
	g.Positions = positions
	g.require(geoLineFieldPositions)
}

func (g *GeoLine) UnmarshalJSON(data []byte) error {
	type unmarshaler GeoLine
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GeoLine(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GeoLine) MarshalJSON() ([]byte, error) {
	type embed GeoLine
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GeoLine) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

var (
	geoPointFieldPosition = big.NewInt(1 << 0)
)

// A point shaped geo-entity.
//
//	See https://datatracker.ietf.org/doc/html/rfc7946#section-3.1.2
type GeoPoint struct {
	Position *Position `json:"position,omitempty" url:"position,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GeoPoint) GetPosition() *Position {
	if g == nil {
		return nil
	}
	return g.Position
}

func (g *GeoPoint) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GeoPoint) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetPosition sets the Position field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoPoint) SetPosition(position *Position) {
	g.Position = position
	g.require(geoPointFieldPosition)
}

func (g *GeoPoint) UnmarshalJSON(data []byte) error {
	type unmarshaler GeoPoint
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GeoPoint(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GeoPoint) MarshalJSON() ([]byte, error) {
	type embed GeoPoint
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GeoPoint) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

var (
	geoPolygonFieldRings       = big.NewInt(1 << 0)
	geoPolygonFieldIsRectangle = big.NewInt(1 << 1)
)

// A polygon shaped geo-entity.
//
//	See https://datatracker.ietf.org/doc/html/rfc7946#section-3.1.6, only canonical representations accepted
type GeoPolygon struct {
	// An array of LinearRings where the first item is the exterior ring and subsequent items are interior rings.
	Rings []*LinearRing `json:"rings,omitempty" url:"rings,omitempty"`
	// An extension hint that this polygon is a rectangle. When true this implies several things:
	//   - exactly 1 linear ring with 5 points (starting corner, 3 other corners and start again)
	//   - each point has the same altitude corresponding with the plane of the rectangle
	//   - each point has the same height (either all present and equal, or all not present)
	IsRectangle *bool `json:"isRectangle,omitempty" url:"isRectangle,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GeoPolygon) GetRings() []*LinearRing {
	if g == nil {
		return nil
	}
	return g.Rings
}

func (g *GeoPolygon) GetIsRectangle() *bool {
	if g == nil {
		return nil
	}
	return g.IsRectangle
}

func (g *GeoPolygon) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GeoPolygon) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetRings sets the Rings field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoPolygon) SetRings(rings []*LinearRing) {
	g.Rings = rings
	g.require(geoPolygonFieldRings)
}

// SetIsRectangle sets the IsRectangle field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoPolygon) SetIsRectangle(isRectangle *bool) {
	g.IsRectangle = isRectangle
	g.require(geoPolygonFieldIsRectangle)
}

func (g *GeoPolygon) UnmarshalJSON(data []byte) error {
	type unmarshaler GeoPolygon
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GeoPolygon(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GeoPolygon) MarshalJSON() ([]byte, error) {
	type embed GeoPolygon
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GeoPolygon) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

var (
	geoPolygonPositionFieldPosition = big.NewInt(1 << 0)
	geoPolygonPositionFieldHeightM  = big.NewInt(1 << 1)
)

// A position in a GeoPolygon with an optional extruded height.
type GeoPolygonPosition struct {
	// base position. if no altitude set, its on the ground.
	Position *Position `json:"position,omitempty" url:"position,omitempty"`
	// optional height above base position to extrude in meters.
	//
	//	for a given polygon, all points should have a height or none of them.
	//	strictly GeoJSON compatible polygons will not have this set.
	HeightM *float64 `json:"heightM,omitempty" url:"heightM,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GeoPolygonPosition) GetPosition() *Position {
	if g == nil {
		return nil
	}
	return g.Position
}

func (g *GeoPolygonPosition) GetHeightM() *float64 {
	if g == nil {
		return nil
	}
	return g.HeightM
}

func (g *GeoPolygonPosition) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GeoPolygonPosition) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetPosition sets the Position field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoPolygonPosition) SetPosition(position *Position) {
	g.Position = position
	g.require(geoPolygonPositionFieldPosition)
}

// SetHeightM sets the HeightM field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoPolygonPosition) SetHeightM(heightM *float64) {
	g.HeightM = heightM
	g.require(geoPolygonPositionFieldHeightM)
}

func (g *GeoPolygonPosition) UnmarshalJSON(data []byte) error {
	type unmarshaler GeoPolygonPosition
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GeoPolygonPosition(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GeoPolygonPosition) MarshalJSON() ([]byte, error) {
	type embed GeoPolygonPosition
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GeoPolygonPosition) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

var (
	geoShapeFieldPoint     = big.NewInt(1 << 0)
	geoShapeFieldLine      = big.NewInt(1 << 1)
	geoShapeFieldPolygon   = big.NewInt(1 << 2)
	geoShapeFieldEllipse   = big.NewInt(1 << 3)
	geoShapeFieldEllipsoid = big.NewInt(1 << 4)
)

// A component that describes the shape of a geo-entity.
type GeoShape struct {
	Point     *GeoPoint     `json:"point,omitempty" url:"point,omitempty"`
	Line      *GeoLine      `json:"line,omitempty" url:"line,omitempty"`
	Polygon   *GeoPolygon   `json:"polygon,omitempty" url:"polygon,omitempty"`
	Ellipse   *GeoEllipse   `json:"ellipse,omitempty" url:"ellipse,omitempty"`
	Ellipsoid *GeoEllipsoid `json:"ellipsoid,omitempty" url:"ellipsoid,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GeoShape) GetPoint() *GeoPoint {
	if g == nil {
		return nil
	}
	return g.Point
}

func (g *GeoShape) GetLine() *GeoLine {
	if g == nil {
		return nil
	}
	return g.Line
}

func (g *GeoShape) GetPolygon() *GeoPolygon {
	if g == nil {
		return nil
	}
	return g.Polygon
}

func (g *GeoShape) GetEllipse() *GeoEllipse {
	if g == nil {
		return nil
	}
	return g.Ellipse
}

func (g *GeoShape) GetEllipsoid() *GeoEllipsoid {
	if g == nil {
		return nil
	}
	return g.Ellipsoid
}

func (g *GeoShape) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GeoShape) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetPoint sets the Point field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoShape) SetPoint(point *GeoPoint) {
	g.Point = point
	g.require(geoShapeFieldPoint)
}

// SetLine sets the Line field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoShape) SetLine(line *GeoLine) {
	g.Line = line
	g.require(geoShapeFieldLine)
}

// SetPolygon sets the Polygon field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoShape) SetPolygon(polygon *GeoPolygon) {
	g.Polygon = polygon
	g.require(geoShapeFieldPolygon)
}

// SetEllipse sets the Ellipse field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoShape) SetEllipse(ellipse *GeoEllipse) {
	g.Ellipse = ellipse
	g.require(geoShapeFieldEllipse)
}

// SetEllipsoid sets the Ellipsoid field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoShape) SetEllipsoid(ellipsoid *GeoEllipsoid) {
	g.Ellipsoid = ellipsoid
	g.require(geoShapeFieldEllipsoid)
}

func (g *GeoShape) UnmarshalJSON(data []byte) error {
	type unmarshaler GeoShape
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GeoShape(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GeoShape) MarshalJSON() ([]byte, error) {
	type embed GeoShape
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GeoShape) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

var (
	geoVisualDetailsFieldFillColor = big.NewInt(1 << 0)
	geoVisualDetailsFieldLineColor = big.NewInt(1 << 1)
)

// Details specific to displaying a geo-entity
type GeoVisualDetails struct {
	// Describes the fill color of a geo-entity.
	FillColor *Color `json:"fillColor,omitempty" url:"fillColor,omitempty"`
	// Describes the line color of a geo-entity.
	LineColor *Color `json:"lineColor,omitempty" url:"lineColor,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GeoVisualDetails) GetFillColor() *Color {
	if g == nil {
		return nil
	}
	return g.FillColor
}

func (g *GeoVisualDetails) GetLineColor() *Color {
	if g == nil {
		return nil
	}
	return g.LineColor
}

func (g *GeoVisualDetails) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GeoVisualDetails) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetFillColor sets the FillColor field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoVisualDetails) SetFillColor(fillColor *Color) {
	g.FillColor = fillColor
	g.require(geoVisualDetailsFieldFillColor)
}

// SetLineColor sets the LineColor field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GeoVisualDetails) SetLineColor(lineColor *Color) {
	g.LineColor = lineColor
	g.require(geoVisualDetailsFieldLineColor)
}

func (g *GeoVisualDetails) UnmarshalJSON(data []byte) error {
	type unmarshaler GeoVisualDetails
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GeoVisualDetails(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GeoVisualDetails) MarshalJSON() ([]byte, error) {
	type embed GeoVisualDetails
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GeoVisualDetails) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

var (
	googleRPCStatusFieldCode    = big.NewInt(1 << 0)
	googleRPCStatusFieldMessage = big.NewInt(1 << 1)
	googleRPCStatusFieldDetails = big.NewInt(1 << 2)
)

// The `Status` type defines a logical error model that is suitable for different programming environments, including REST APIs and RPC APIs. It is used by [gRPC](https://github.com/grpc). Each `Status` message contains three pieces of data: error code, error message, and error details. You can find out more about this error model and how to work with it in the [API Design Guide](https://cloud.google.com/apis/design/errors).
type GoogleRPCStatus struct {
	// The status code, which should be an enum value of [google.rpc.Code][google.rpc.Code].
	Code *int `json:"code,omitempty" url:"code,omitempty"`
	// A developer-facing error message, which should be in English. Any user-facing error message should be localized and sent in the [google.rpc.Status.details][google.rpc.Status.details] field, or localized by the client.
	Message *string `json:"message,omitempty" url:"message,omitempty"`
	// A list of messages that carry the error details.  There is a common set of message types for APIs to use.
	Details []*GoogleProtobufAny `json:"details,omitempty" url:"details,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GoogleRPCStatus) GetCode() *int {
	if g == nil {
		return nil
	}
	return g.Code
}

func (g *GoogleRPCStatus) GetMessage() *string {
	if g == nil {
		return nil
	}
	return g.Message
}

func (g *GoogleRPCStatus) GetDetails() []*GoogleProtobufAny {
	if g == nil {
		return nil
	}
	return g.Details
}

func (g *GoogleRPCStatus) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GoogleRPCStatus) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetCode sets the Code field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GoogleRPCStatus) SetCode(code *int) {
	g.Code = code
	g.require(googleRPCStatusFieldCode)
}

// SetMessage sets the Message field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GoogleRPCStatus) SetMessage(message *string) {
	g.Message = message
	g.require(googleRPCStatusFieldMessage)
}

// SetDetails sets the Details field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GoogleRPCStatus) SetDetails(details []*GoogleProtobufAny) {
	g.Details = details
	g.require(googleRPCStatusFieldDetails)
}

func (g *GoogleRPCStatus) UnmarshalJSON(data []byte) error {
	type unmarshaler GoogleRPCStatus
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GoogleRPCStatus(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GoogleRPCStatus) MarshalJSON() ([]byte, error) {
	type embed GoogleRPCStatus
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GoogleRPCStatus) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

// A GroupChild relationship is a uni-directional relationship indicating that (1) this entity
//
//	represents an Entity Group and (2) the related entity is a child member of this group. The presence of this
//	relationship alone determines that the type of group is an Entity Group.
type GroupChild struct {

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GroupChild) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GroupChild) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

func (g *GroupChild) UnmarshalJSON(data []byte) error {
	type unmarshaler GroupChild
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GroupChild(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GroupChild) MarshalJSON() ([]byte, error) {
	type embed GroupChild
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GroupChild) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

var (
	groupDetailsFieldTeam                  = big.NewInt(1 << 0)
	groupDetailsFieldPlatformSubcomponents = big.NewInt(1 << 1)
	groupDetailsFieldEchelon               = big.NewInt(1 << 2)
)

// Details related to grouping for this entity
type GroupDetails struct {
	Team                  *Team                  `json:"team,omitempty" url:"team,omitempty"`
	PlatformSubcomponents *PlatformSubcomponents `json:"platformSubcomponents,omitempty" url:"platformSubcomponents,omitempty"`
	Echelon               *Echelon               `json:"echelon,omitempty" url:"echelon,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GroupDetails) GetTeam() *Team {
	if g == nil {
		return nil
	}
	return g.Team
}

func (g *GroupDetails) GetPlatformSubcomponents() *PlatformSubcomponents {
	if g == nil {
		return nil
	}
	return g.PlatformSubcomponents
}

func (g *GroupDetails) GetEchelon() *Echelon {
	if g == nil {
		return nil
	}
	return g.Echelon
}

func (g *GroupDetails) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GroupDetails) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetTeam sets the Team field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GroupDetails) SetTeam(team *Team) {
	g.Team = team
	g.require(groupDetailsFieldTeam)
}

// SetPlatformSubcomponents sets the PlatformSubcomponents field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GroupDetails) SetPlatformSubcomponents(platformSubcomponents *PlatformSubcomponents) {
	g.PlatformSubcomponents = platformSubcomponents
	g.require(groupDetailsFieldPlatformSubcomponents)
}

// SetEchelon sets the Echelon field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GroupDetails) SetEchelon(echelon *Echelon) {
	g.Echelon = echelon
	g.require(groupDetailsFieldEchelon)
}

func (g *GroupDetails) UnmarshalJSON(data []byte) error {
	type unmarshaler GroupDetails
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GroupDetails(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GroupDetails) MarshalJSON() ([]byte, error) {
	type embed GroupDetails
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GroupDetails) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

// A GroupParent relationship is a uni-directional relationship indicating that this entity is a member of
//
//	the Entity Group represented by the related entity. The presence of this relationship alone determines that
//	the type of group that this entity is a member of is an Entity Group.
type GroupParent struct {

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GroupParent) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GroupParent) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

func (g *GroupParent) UnmarshalJSON(data []byte) error {
	type unmarshaler GroupParent
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GroupParent(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GroupParent) MarshalJSON() ([]byte, error) {
	type embed GroupParent
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GroupParent) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

var (
	healthFieldConnectionStatus = big.NewInt(1 << 0)
	healthFieldHealthStatus     = big.NewInt(1 << 1)
	healthFieldComponents       = big.NewInt(1 << 2)
	healthFieldUpdateTime       = big.NewInt(1 << 3)
	healthFieldActiveAlerts     = big.NewInt(1 << 4)
)

// General health of the entity as reported by the entity.
type Health struct {
	// Status indicating whether the entity is able to communicate with Entity Manager.
	ConnectionStatus *HealthConnectionStatus `json:"connectionStatus,omitempty" url:"connectionStatus,omitempty"`
	// Top-level health status; typically a roll-up of individual component healths.
	HealthStatus *HealthHealthStatus `json:"healthStatus,omitempty" url:"healthStatus,omitempty"`
	// Health of individual components running on this Entity.
	Components []*ComponentHealth `json:"components,omitempty" url:"components,omitempty"`
	// The update time for the top-level health information.
	//
	//	If this timestamp is unset, the data is assumed to be most recent
	UpdateTime *time.Time `json:"updateTime,omitempty" url:"updateTime,omitempty"`
	// Active alerts indicate a critical change in system state sent by the asset
	//
	//	that must be made known to an operator or consumer of the common operating picture.
	//	Alerts are different from ComponentHealth messages--an active alert does not necessarily
	//	indicate a component is in an unhealthy state. For example, an asset may trigger
	//	an active alert based on fuel levels running low. Alerts should be removed from this list when their conditions
	//	are cleared. In other words, only active alerts should be reported here.
	ActiveAlerts []*Alert `json:"activeAlerts,omitempty" url:"activeAlerts,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (h *Health) GetConnectionStatus() *HealthConnectionStatus {
	if h == nil {
		return nil
	}
	return h.ConnectionStatus
}

func (h *Health) GetHealthStatus() *HealthHealthStatus {
	if h == nil {
		return nil
	}
	return h.HealthStatus
}

func (h *Health) GetComponents() []*ComponentHealth {
	if h == nil {
		return nil
	}
	return h.Components
}

func (h *Health) GetUpdateTime() *time.Time {
	if h == nil {
		return nil
	}
	return h.UpdateTime
}

func (h *Health) GetActiveAlerts() []*Alert {
	if h == nil {
		return nil
	}
	return h.ActiveAlerts
}

func (h *Health) GetExtraProperties() map[string]interface{} {
	if h == nil {
		return nil
	}
	return h.extraProperties
}

func (h *Health) require(field *big.Int) {
	next := new(big.Int)
	if h.explicitFields != nil {
		next.Set(h.explicitFields)
	}
	next.Or(next, field)
	h.explicitFields = next
}

// SetConnectionStatus sets the ConnectionStatus field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (h *Health) SetConnectionStatus(connectionStatus *HealthConnectionStatus) {
	h.ConnectionStatus = connectionStatus
	h.require(healthFieldConnectionStatus)
}

// SetHealthStatus sets the HealthStatus field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (h *Health) SetHealthStatus(healthStatus *HealthHealthStatus) {
	h.HealthStatus = healthStatus
	h.require(healthFieldHealthStatus)
}

// SetComponents sets the Components field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (h *Health) SetComponents(components []*ComponentHealth) {
	h.Components = components
	h.require(healthFieldComponents)
}

// SetUpdateTime sets the UpdateTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (h *Health) SetUpdateTime(updateTime *time.Time) {
	h.UpdateTime = updateTime
	h.require(healthFieldUpdateTime)
}

// SetActiveAlerts sets the ActiveAlerts field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (h *Health) SetActiveAlerts(activeAlerts []*Alert) {
	h.ActiveAlerts = activeAlerts
	h.require(healthFieldActiveAlerts)
}

func (h *Health) UnmarshalJSON(data []byte) error {
	type embed Health
	var unmarshaler = struct {
		embed
		UpdateTime *internal.DateTime `json:"updateTime,omitempty"`
	}{
		embed: embed(*h),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*h = Health(unmarshaler.embed)
	h.UpdateTime = unmarshaler.UpdateTime.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *h)
	if err != nil {
		return err
	}
	h.extraProperties = extraProperties
	h.rawJSON = json.RawMessage(data)
	return nil
}

func (h *Health) MarshalJSON() ([]byte, error) {
	type embed Health
	var marshaler = struct {
		embed
		UpdateTime *internal.DateTime `json:"updateTime,omitempty"`
	}{
		embed:      embed(*h),
		UpdateTime: internal.NewOptionalDateTime(h.UpdateTime),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, h.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (h *Health) String() string {
	if h == nil {
		return "<nil>"
	}
	if len(h.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(h.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(h); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", h)
}

// Status indicating whether the entity is able to communicate with Entity Manager.
type HealthConnectionStatus string

const (
	HealthConnectionStatusConnectionStatusInvalid HealthConnectionStatus = "CONNECTION_STATUS_INVALID"
	HealthConnectionStatusConnectionStatusOnline  HealthConnectionStatus = "CONNECTION_STATUS_ONLINE"
	HealthConnectionStatusConnectionStatusOffline HealthConnectionStatus = "CONNECTION_STATUS_OFFLINE"
)

func NewHealthConnectionStatusFromString(s string) (HealthConnectionStatus, error) {
	switch s {
	case "CONNECTION_STATUS_INVALID":
		return HealthConnectionStatusConnectionStatusInvalid, nil
	case "CONNECTION_STATUS_ONLINE":
		return HealthConnectionStatusConnectionStatusOnline, nil
	case "CONNECTION_STATUS_OFFLINE":
		return HealthConnectionStatusConnectionStatusOffline, nil
	}
	var t HealthConnectionStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (h HealthConnectionStatus) Ptr() *HealthConnectionStatus {
	return &h
}

// Top-level health status; typically a roll-up of individual component healths.
type HealthHealthStatus string

const (
	HealthHealthStatusHealthStatusInvalid  HealthHealthStatus = "HEALTH_STATUS_INVALID"
	HealthHealthStatusHealthStatusHealthy  HealthHealthStatus = "HEALTH_STATUS_HEALTHY"
	HealthHealthStatusHealthStatusWarn     HealthHealthStatus = "HEALTH_STATUS_WARN"
	HealthHealthStatusHealthStatusFail     HealthHealthStatus = "HEALTH_STATUS_FAIL"
	HealthHealthStatusHealthStatusOffline  HealthHealthStatus = "HEALTH_STATUS_OFFLINE"
	HealthHealthStatusHealthStatusNotReady HealthHealthStatus = "HEALTH_STATUS_NOT_READY"
)

func NewHealthHealthStatusFromString(s string) (HealthHealthStatus, error) {
	switch s {
	case "HEALTH_STATUS_INVALID":
		return HealthHealthStatusHealthStatusInvalid, nil
	case "HEALTH_STATUS_HEALTHY":
		return HealthHealthStatusHealthStatusHealthy, nil
	case "HEALTH_STATUS_WARN":
		return HealthHealthStatusHealthStatusWarn, nil
	case "HEALTH_STATUS_FAIL":
		return HealthHealthStatusHealthStatusFail, nil
	case "HEALTH_STATUS_OFFLINE":
		return HealthHealthStatusHealthStatusOffline, nil
	case "HEALTH_STATUS_NOT_READY":
		return HealthHealthStatusHealthStatusNotReady, nil
	}
	var t HealthHealthStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (h HealthHealthStatus) Ptr() *HealthHealthStatus {
	return &h
}

var (
	heartbeatObjectFieldTimestamp = big.NewInt(1 << 0)
)

type HeartbeatObject struct {
	// The timestamp at which the heartbeat message was sent.
	Timestamp *string `json:"timestamp,omitempty" url:"timestamp,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (h *HeartbeatObject) GetTimestamp() *string {
	if h == nil {
		return nil
	}
	return h.Timestamp
}

func (h *HeartbeatObject) GetExtraProperties() map[string]interface{} {
	if h == nil {
		return nil
	}
	return h.extraProperties
}

func (h *HeartbeatObject) require(field *big.Int) {
	next := new(big.Int)
	if h.explicitFields != nil {
		next.Set(h.explicitFields)
	}
	next.Or(next, field)
	h.explicitFields = next
}

// SetTimestamp sets the Timestamp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (h *HeartbeatObject) SetTimestamp(timestamp *string) {
	h.Timestamp = timestamp
	h.require(heartbeatObjectFieldTimestamp)
}

func (h *HeartbeatObject) UnmarshalJSON(data []byte) error {
	type unmarshaler HeartbeatObject
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*h = HeartbeatObject(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *h)
	if err != nil {
		return err
	}
	h.extraProperties = extraProperties
	h.rawJSON = json.RawMessage(data)
	return nil
}

func (h *HeartbeatObject) MarshalJSON() ([]byte, error) {
	type embed HeartbeatObject
	var marshaler = struct {
		embed
	}{
		embed: embed(*h),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, h.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (h *HeartbeatObject) String() string {
	if h == nil {
		return "<nil>"
	}
	if len(h.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(h.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(h); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", h)
}

var (
	highValueTargetFieldIsHighValueTarget  = big.NewInt(1 << 0)
	highValueTargetFieldTargetPriority     = big.NewInt(1 << 1)
	highValueTargetFieldTargetMatches      = big.NewInt(1 << 2)
	highValueTargetFieldIsHighPayoffTarget = big.NewInt(1 << 3)
)

// Describes whether something is a high value target or not.
type HighValueTarget struct {
	// Indicates whether the target matches any description from a high value target list.
	IsHighValueTarget *bool `json:"isHighValueTarget,omitempty" url:"isHighValueTarget,omitempty"`
	// The priority associated with the target. If the target's description appears on multiple high value target lists,
	//
	//	the priority will be a reflection of the highest priority of all of those list's target description.
	//
	//	A lower value indicates the target is of a higher priority, with 1 being the highest possible priority. A value of
	//	0 indicates there is no priority associated with this target.
	TargetPriority *int `json:"targetPriority,omitempty" url:"targetPriority,omitempty"`
	// All of the high value target descriptions that the target matches against.
	TargetMatches []*HighValueTargetMatch `json:"targetMatches,omitempty" url:"targetMatches,omitempty"`
	// Indicates whether the target is a 'High Payoff Target'. Targets can be one or both of high value and high payoff.
	IsHighPayoffTarget *bool `json:"isHighPayoffTarget,omitempty" url:"isHighPayoffTarget,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (h *HighValueTarget) GetIsHighValueTarget() *bool {
	if h == nil {
		return nil
	}
	return h.IsHighValueTarget
}

func (h *HighValueTarget) GetTargetPriority() *int {
	if h == nil {
		return nil
	}
	return h.TargetPriority
}

func (h *HighValueTarget) GetTargetMatches() []*HighValueTargetMatch {
	if h == nil {
		return nil
	}
	return h.TargetMatches
}

func (h *HighValueTarget) GetIsHighPayoffTarget() *bool {
	if h == nil {
		return nil
	}
	return h.IsHighPayoffTarget
}

func (h *HighValueTarget) GetExtraProperties() map[string]interface{} {
	if h == nil {
		return nil
	}
	return h.extraProperties
}

func (h *HighValueTarget) require(field *big.Int) {
	next := new(big.Int)
	if h.explicitFields != nil {
		next.Set(h.explicitFields)
	}
	next.Or(next, field)
	h.explicitFields = next
}

// SetIsHighValueTarget sets the IsHighValueTarget field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (h *HighValueTarget) SetIsHighValueTarget(isHighValueTarget *bool) {
	h.IsHighValueTarget = isHighValueTarget
	h.require(highValueTargetFieldIsHighValueTarget)
}

// SetTargetPriority sets the TargetPriority field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (h *HighValueTarget) SetTargetPriority(targetPriority *int) {
	h.TargetPriority = targetPriority
	h.require(highValueTargetFieldTargetPriority)
}

// SetTargetMatches sets the TargetMatches field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (h *HighValueTarget) SetTargetMatches(targetMatches []*HighValueTargetMatch) {
	h.TargetMatches = targetMatches
	h.require(highValueTargetFieldTargetMatches)
}

// SetIsHighPayoffTarget sets the IsHighPayoffTarget field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (h *HighValueTarget) SetIsHighPayoffTarget(isHighPayoffTarget *bool) {
	h.IsHighPayoffTarget = isHighPayoffTarget
	h.require(highValueTargetFieldIsHighPayoffTarget)
}

func (h *HighValueTarget) UnmarshalJSON(data []byte) error {
	type unmarshaler HighValueTarget
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*h = HighValueTarget(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *h)
	if err != nil {
		return err
	}
	h.extraProperties = extraProperties
	h.rawJSON = json.RawMessage(data)
	return nil
}

func (h *HighValueTarget) MarshalJSON() ([]byte, error) {
	type embed HighValueTarget
	var marshaler = struct {
		embed
	}{
		embed: embed(*h),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, h.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (h *HighValueTarget) String() string {
	if h == nil {
		return "<nil>"
	}
	if len(h.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(h.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(h); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", h)
}

var (
	highValueTargetMatchFieldHighValueTargetListID        = big.NewInt(1 << 0)
	highValueTargetMatchFieldHighValueTargetDescriptionID = big.NewInt(1 << 1)
)

type HighValueTargetMatch struct {
	// The ID of the high value target list that matches the target description.
	HighValueTargetListID *string `json:"highValueTargetListId,omitempty" url:"highValueTargetListId,omitempty"`
	// The ID of the specific high value target description within a high value target list that was matched against.
	//
	//	The ID is considered to be a globally unique identifier across all high value target IDs.
	HighValueTargetDescriptionID *string `json:"highValueTargetDescriptionId,omitempty" url:"highValueTargetDescriptionId,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (h *HighValueTargetMatch) GetHighValueTargetListID() *string {
	if h == nil {
		return nil
	}
	return h.HighValueTargetListID
}

func (h *HighValueTargetMatch) GetHighValueTargetDescriptionID() *string {
	if h == nil {
		return nil
	}
	return h.HighValueTargetDescriptionID
}

func (h *HighValueTargetMatch) GetExtraProperties() map[string]interface{} {
	if h == nil {
		return nil
	}
	return h.extraProperties
}

func (h *HighValueTargetMatch) require(field *big.Int) {
	next := new(big.Int)
	if h.explicitFields != nil {
		next.Set(h.explicitFields)
	}
	next.Or(next, field)
	h.explicitFields = next
}

// SetHighValueTargetListID sets the HighValueTargetListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (h *HighValueTargetMatch) SetHighValueTargetListID(highValueTargetListID *string) {
	h.HighValueTargetListID = highValueTargetListID
	h.require(highValueTargetMatchFieldHighValueTargetListID)
}

// SetHighValueTargetDescriptionID sets the HighValueTargetDescriptionID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (h *HighValueTargetMatch) SetHighValueTargetDescriptionID(highValueTargetDescriptionID *string) {
	h.HighValueTargetDescriptionID = highValueTargetDescriptionID
	h.require(highValueTargetMatchFieldHighValueTargetDescriptionID)
}

func (h *HighValueTargetMatch) UnmarshalJSON(data []byte) error {
	type unmarshaler HighValueTargetMatch
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*h = HighValueTargetMatch(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *h)
	if err != nil {
		return err
	}
	h.extraProperties = extraProperties
	h.rawJSON = json.RawMessage(data)
	return nil
}

func (h *HighValueTargetMatch) MarshalJSON() ([]byte, error) {
	type embed HighValueTargetMatch
	var marshaler = struct {
		embed
	}{
		embed: embed(*h),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, h.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (h *HighValueTargetMatch) String() string {
	if h == nil {
		return "<nil>"
	}
	if len(h.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(h.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(h); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", h)
}

var (
	indicatorsFieldSimulated  = big.NewInt(1 << 0)
	indicatorsFieldExercise   = big.NewInt(1 << 1)
	indicatorsFieldEmergency  = big.NewInt(1 << 2)
	indicatorsFieldC2         = big.NewInt(1 << 3)
	indicatorsFieldEgressable = big.NewInt(1 << 4)
	indicatorsFieldStarred    = big.NewInt(1 << 5)
)

// Indicators to describe entity to consumers.
type Indicators struct {
	Simulated *bool `json:"simulated,omitempty" url:"simulated,omitempty"`
	Exercise  *bool `json:"exercise,omitempty" url:"exercise,omitempty"`
	Emergency *bool `json:"emergency,omitempty" url:"emergency,omitempty"`
	C2        *bool `json:"c2,omitempty" url:"c2,omitempty"`
	// Indicates the Entity should be egressed to external sources.
	//
	//	Integrations choose how the egressing happens (e.g. if an Entity needs fuzzing).
	Egressable *bool `json:"egressable,omitempty" url:"egressable,omitempty"`
	// A signal of arbitrary importance such that the entity should be globally marked for all users
	Starred *bool `json:"starred,omitempty" url:"starred,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (i *Indicators) GetSimulated() *bool {
	if i == nil {
		return nil
	}
	return i.Simulated
}

func (i *Indicators) GetExercise() *bool {
	if i == nil {
		return nil
	}
	return i.Exercise
}

func (i *Indicators) GetEmergency() *bool {
	if i == nil {
		return nil
	}
	return i.Emergency
}

func (i *Indicators) GetC2() *bool {
	if i == nil {
		return nil
	}
	return i.C2
}

func (i *Indicators) GetEgressable() *bool {
	if i == nil {
		return nil
	}
	return i.Egressable
}

func (i *Indicators) GetStarred() *bool {
	if i == nil {
		return nil
	}
	return i.Starred
}

func (i *Indicators) GetExtraProperties() map[string]interface{} {
	if i == nil {
		return nil
	}
	return i.extraProperties
}

func (i *Indicators) require(field *big.Int) {
	next := new(big.Int)
	if i.explicitFields != nil {
		next.Set(i.explicitFields)
	}
	next.Or(next, field)
	i.explicitFields = next
}

// SetSimulated sets the Simulated field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (i *Indicators) SetSimulated(simulated *bool) {
	i.Simulated = simulated
	i.require(indicatorsFieldSimulated)
}

// SetExercise sets the Exercise field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (i *Indicators) SetExercise(exercise *bool) {
	i.Exercise = exercise
	i.require(indicatorsFieldExercise)
}

// SetEmergency sets the Emergency field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (i *Indicators) SetEmergency(emergency *bool) {
	i.Emergency = emergency
	i.require(indicatorsFieldEmergency)
}

// SetC2 sets the C2 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (i *Indicators) SetC2(c2 *bool) {
	i.C2 = c2
	i.require(indicatorsFieldC2)
}

// SetEgressable sets the Egressable field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (i *Indicators) SetEgressable(egressable *bool) {
	i.Egressable = egressable
	i.require(indicatorsFieldEgressable)
}

// SetStarred sets the Starred field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (i *Indicators) SetStarred(starred *bool) {
	i.Starred = starred
	i.require(indicatorsFieldStarred)
}

func (i *Indicators) UnmarshalJSON(data []byte) error {
	type unmarshaler Indicators
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*i = Indicators(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *i)
	if err != nil {
		return err
	}
	i.extraProperties = extraProperties
	i.rawJSON = json.RawMessage(data)
	return nil
}

func (i *Indicators) MarshalJSON() ([]byte, error) {
	type embed Indicators
	var marshaler = struct {
		embed
	}{
		embed: embed(*i),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, i.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (i *Indicators) String() string {
	if i == nil {
		return "<nil>"
	}
	if len(i.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(i.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(i); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", i)
}

var (
	kinematicsFieldKinematicsGeodetic   = big.NewInt(1 << 0)
	kinematicsFieldKinematicsGeocentric = big.NewInt(1 << 1)
)

// Kinematics of the entity, including its location, location uncertainty, motion, attitude, and the time the
//
//	kinematics were measured.
//
//	Only one of the fields on this message is expected to be set when publishing an entity.
type Kinematics struct {
	// Kinematics measured in a geodetic (WGS84 latitude/longitude/altitude and ENU) reference frame.
	KinematicsGeodetic *KinematicsGeodetic `json:"kinematicsGeodetic,omitempty" url:"kinematicsGeodetic,omitempty"`
	// Kinematics measured in a geocentric (ECEF) reference frame.
	KinematicsGeocentric *KinematicsGeocentric `json:"kinematicsGeocentric,omitempty" url:"kinematicsGeocentric,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (k *Kinematics) GetKinematicsGeodetic() *KinematicsGeodetic {
	if k == nil {
		return nil
	}
	return k.KinematicsGeodetic
}

func (k *Kinematics) GetKinematicsGeocentric() *KinematicsGeocentric {
	if k == nil {
		return nil
	}
	return k.KinematicsGeocentric
}

func (k *Kinematics) GetExtraProperties() map[string]interface{} {
	if k == nil {
		return nil
	}
	return k.extraProperties
}

func (k *Kinematics) require(field *big.Int) {
	next := new(big.Int)
	if k.explicitFields != nil {
		next.Set(k.explicitFields)
	}
	next.Or(next, field)
	k.explicitFields = next
}

// SetKinematicsGeodetic sets the KinematicsGeodetic field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (k *Kinematics) SetKinematicsGeodetic(kinematicsGeodetic *KinematicsGeodetic) {
	k.KinematicsGeodetic = kinematicsGeodetic
	k.require(kinematicsFieldKinematicsGeodetic)
}

// SetKinematicsGeocentric sets the KinematicsGeocentric field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (k *Kinematics) SetKinematicsGeocentric(kinematicsGeocentric *KinematicsGeocentric) {
	k.KinematicsGeocentric = kinematicsGeocentric
	k.require(kinematicsFieldKinematicsGeocentric)
}

func (k *Kinematics) UnmarshalJSON(data []byte) error {
	type unmarshaler Kinematics
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*k = Kinematics(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *k)
	if err != nil {
		return err
	}
	k.extraProperties = extraProperties
	k.rawJSON = json.RawMessage(data)
	return nil
}

func (k *Kinematics) MarshalJSON() ([]byte, error) {
	type embed Kinematics
	var marshaler = struct {
		embed
	}{
		embed: embed(*k),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, k.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (k *Kinematics) String() string {
	if k == nil {
		return "<nil>"
	}
	if len(k.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(k.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(k); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", k)
}

var (
	kinematicsGeocentricFieldLocation                = big.NewInt(1 << 0)
	kinematicsGeocentricFieldLocationUncertaintyEcef = big.NewInt(1 << 1)
	kinematicsGeocentricFieldVelocityEcefMPerS       = big.NewInt(1 << 2)
	kinematicsGeocentricFieldVelocityUncertaintyEcef = big.NewInt(1 << 3)
	kinematicsGeocentricFieldAccelerationMPerS2      = big.NewInt(1 << 4)
	kinematicsGeocentricFieldAttitudeEcef            = big.NewInt(1 << 5)
	kinematicsGeocentricFieldMeasurementTime         = big.NewInt(1 << 6)
)

type KinematicsGeocentric struct {
	// The location of the entity, measured in the ECEF reference frame.
	Location *LocationGeocentricEcef `json:"location,omitempty" url:"location,omitempty"`
	// Location uncertainty of this measurement, measured in the ECEF frame.
	LocationUncertaintyEcef *TMat3 `json:"locationUncertaintyEcef,omitempty" url:"locationUncertaintyEcef,omitempty"`
	// Velocity in the ECEF frame, measured in meters per second.
	VelocityEcefMPerS *Vec3 `json:"velocityEcefMPerS,omitempty" url:"velocityEcefMPerS,omitempty"`
	// A 3x3 covariance matrix representing the uncertainty of the velocity measurement.
	VelocityUncertaintyEcef *TMat3 `json:"velocityUncertaintyEcef,omitempty" url:"velocityUncertaintyEcef,omitempty"`
	// The entity's acceleration in meters per second squared.
	AccelerationMPerS2 *Vec3 `json:"accelerationMPerS2,omitempty" url:"accelerationMPerS2,omitempty"`
	// Quaternion that rotates the X unit vector in the entity's body frame (assumed to be front-left-up) [1,0,0]
	//
	//	to the entity's orientation unit vector in the ECEF frame at the entity's location.
	AttitudeEcef *Quaternion `json:"attitudeEcef,omitempty" url:"attitudeEcef,omitempty"`
	// The time when these kinematics were measured by the sensor. For tracks, this represents when the sensor made
	//
	//	the observation that produced these kinematics. For asset pose data, this represents the system time when the
	//	pose was captured.
	MeasurementTime *time.Time `json:"measurementTime,omitempty" url:"measurementTime,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (k *KinematicsGeocentric) GetLocation() *LocationGeocentricEcef {
	if k == nil {
		return nil
	}
	return k.Location
}

func (k *KinematicsGeocentric) GetLocationUncertaintyEcef() *TMat3 {
	if k == nil {
		return nil
	}
	return k.LocationUncertaintyEcef
}

func (k *KinematicsGeocentric) GetVelocityEcefMPerS() *Vec3 {
	if k == nil {
		return nil
	}
	return k.VelocityEcefMPerS
}

func (k *KinematicsGeocentric) GetVelocityUncertaintyEcef() *TMat3 {
	if k == nil {
		return nil
	}
	return k.VelocityUncertaintyEcef
}

func (k *KinematicsGeocentric) GetAccelerationMPerS2() *Vec3 {
	if k == nil {
		return nil
	}
	return k.AccelerationMPerS2
}

func (k *KinematicsGeocentric) GetAttitudeEcef() *Quaternion {
	if k == nil {
		return nil
	}
	return k.AttitudeEcef
}

func (k *KinematicsGeocentric) GetMeasurementTime() *time.Time {
	if k == nil {
		return nil
	}
	return k.MeasurementTime
}

func (k *KinematicsGeocentric) GetExtraProperties() map[string]interface{} {
	if k == nil {
		return nil
	}
	return k.extraProperties
}

func (k *KinematicsGeocentric) require(field *big.Int) {
	next := new(big.Int)
	if k.explicitFields != nil {
		next.Set(k.explicitFields)
	}
	next.Or(next, field)
	k.explicitFields = next
}

// SetLocation sets the Location field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (k *KinematicsGeocentric) SetLocation(location *LocationGeocentricEcef) {
	k.Location = location
	k.require(kinematicsGeocentricFieldLocation)
}

// SetLocationUncertaintyEcef sets the LocationUncertaintyEcef field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (k *KinematicsGeocentric) SetLocationUncertaintyEcef(locationUncertaintyEcef *TMat3) {
	k.LocationUncertaintyEcef = locationUncertaintyEcef
	k.require(kinematicsGeocentricFieldLocationUncertaintyEcef)
}

// SetVelocityEcefMPerS sets the VelocityEcefMPerS field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (k *KinematicsGeocentric) SetVelocityEcefMPerS(velocityEcefMPerS *Vec3) {
	k.VelocityEcefMPerS = velocityEcefMPerS
	k.require(kinematicsGeocentricFieldVelocityEcefMPerS)
}

// SetVelocityUncertaintyEcef sets the VelocityUncertaintyEcef field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (k *KinematicsGeocentric) SetVelocityUncertaintyEcef(velocityUncertaintyEcef *TMat3) {
	k.VelocityUncertaintyEcef = velocityUncertaintyEcef
	k.require(kinematicsGeocentricFieldVelocityUncertaintyEcef)
}

// SetAccelerationMPerS2 sets the AccelerationMPerS2 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (k *KinematicsGeocentric) SetAccelerationMPerS2(accelerationMPerS2 *Vec3) {
	k.AccelerationMPerS2 = accelerationMPerS2
	k.require(kinematicsGeocentricFieldAccelerationMPerS2)
}

// SetAttitudeEcef sets the AttitudeEcef field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (k *KinematicsGeocentric) SetAttitudeEcef(attitudeEcef *Quaternion) {
	k.AttitudeEcef = attitudeEcef
	k.require(kinematicsGeocentricFieldAttitudeEcef)
}

// SetMeasurementTime sets the MeasurementTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (k *KinematicsGeocentric) SetMeasurementTime(measurementTime *time.Time) {
	k.MeasurementTime = measurementTime
	k.require(kinematicsGeocentricFieldMeasurementTime)
}

func (k *KinematicsGeocentric) UnmarshalJSON(data []byte) error {
	type embed KinematicsGeocentric
	var unmarshaler = struct {
		embed
		MeasurementTime *internal.DateTime `json:"measurementTime,omitempty"`
	}{
		embed: embed(*k),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*k = KinematicsGeocentric(unmarshaler.embed)
	k.MeasurementTime = unmarshaler.MeasurementTime.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *k)
	if err != nil {
		return err
	}
	k.extraProperties = extraProperties
	k.rawJSON = json.RawMessage(data)
	return nil
}

func (k *KinematicsGeocentric) MarshalJSON() ([]byte, error) {
	type embed KinematicsGeocentric
	var marshaler = struct {
		embed
		MeasurementTime *internal.DateTime `json:"measurementTime,omitempty"`
	}{
		embed:           embed(*k),
		MeasurementTime: internal.NewOptionalDateTime(k.MeasurementTime),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, k.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (k *KinematicsGeocentric) String() string {
	if k == nil {
		return "<nil>"
	}
	if len(k.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(k.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(k); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", k)
}

var (
	kinematicsGeodeticFieldLocation               = big.NewInt(1 << 0)
	kinematicsGeodeticFieldLocationUncertaintyEnu = big.NewInt(1 << 1)
	kinematicsGeodeticFieldVelocityEnuMPerS       = big.NewInt(1 << 2)
	kinematicsGeodeticFieldVelocityUncertaintyEnu = big.NewInt(1 << 3)
	kinematicsGeodeticFieldAccelerationMPerS2     = big.NewInt(1 << 4)
	kinematicsGeodeticFieldAttitudeEnu            = big.NewInt(1 << 5)
	kinematicsGeodeticFieldMeasurementTime        = big.NewInt(1 << 6)
)

type KinematicsGeodetic struct {
	// The location of this entity.
	Location *LocationGeodetic `json:"location,omitempty" url:"location,omitempty"`
	// Location uncertainty of this measurement, measured in the ENU frame. When there are multiple altitude
	//
	//	measurements, this represents the most certain.
	LocationUncertaintyEnu *TMat3 `json:"locationUncertaintyEnu,omitempty" url:"locationUncertaintyEnu,omitempty"`
	// Velocity in the ENU frame, measured in meters per second.
	VelocityEnuMPerS *Vec3 `json:"velocityEnuMPerS,omitempty" url:"velocityEnuMPerS,omitempty"`
	// A 3x3 covariance matrix representing the uncertainty of the velocity measurement.
	VelocityUncertaintyEnu *TMat3 `json:"velocityUncertaintyEnu,omitempty" url:"velocityUncertaintyEnu,omitempty"`
	// The entity's acceleration in meters per second squared.
	AccelerationMPerS2 *Vec3 `json:"accelerationMPerS2,omitempty" url:"accelerationMPerS2,omitempty"`
	// Quaternion that rotates the X unit vector in the entity's body frame (assumed to be front-left-up) [1,0,0]
	//
	//	to the entity's orientation unit vector in the ENU frame at the entity's location.
	AttitudeEnu *Quaternion `json:"attitudeEnu,omitempty" url:"attitudeEnu,omitempty"`
	// The time when these kinematics were measured by the sensor. For tracks, this represents when the sensor made
	//
	//	the observation that produced these kinematics. For asset pose data, this represents the system time when the
	//	pose was captured.
	MeasurementTime *time.Time `json:"measurementTime,omitempty" url:"measurementTime,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (k *KinematicsGeodetic) GetLocation() *LocationGeodetic {
	if k == nil {
		return nil
	}
	return k.Location
}

func (k *KinematicsGeodetic) GetLocationUncertaintyEnu() *TMat3 {
	if k == nil {
		return nil
	}
	return k.LocationUncertaintyEnu
}

func (k *KinematicsGeodetic) GetVelocityEnuMPerS() *Vec3 {
	if k == nil {
		return nil
	}
	return k.VelocityEnuMPerS
}

func (k *KinematicsGeodetic) GetVelocityUncertaintyEnu() *TMat3 {
	if k == nil {
		return nil
	}
	return k.VelocityUncertaintyEnu
}

func (k *KinematicsGeodetic) GetAccelerationMPerS2() *Vec3 {
	if k == nil {
		return nil
	}
	return k.AccelerationMPerS2
}

func (k *KinematicsGeodetic) GetAttitudeEnu() *Quaternion {
	if k == nil {
		return nil
	}
	return k.AttitudeEnu
}

func (k *KinematicsGeodetic) GetMeasurementTime() *time.Time {
	if k == nil {
		return nil
	}
	return k.MeasurementTime
}

func (k *KinematicsGeodetic) GetExtraProperties() map[string]interface{} {
	if k == nil {
		return nil
	}
	return k.extraProperties
}

func (k *KinematicsGeodetic) require(field *big.Int) {
	next := new(big.Int)
	if k.explicitFields != nil {
		next.Set(k.explicitFields)
	}
	next.Or(next, field)
	k.explicitFields = next
}

// SetLocation sets the Location field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (k *KinematicsGeodetic) SetLocation(location *LocationGeodetic) {
	k.Location = location
	k.require(kinematicsGeodeticFieldLocation)
}

// SetLocationUncertaintyEnu sets the LocationUncertaintyEnu field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (k *KinematicsGeodetic) SetLocationUncertaintyEnu(locationUncertaintyEnu *TMat3) {
	k.LocationUncertaintyEnu = locationUncertaintyEnu
	k.require(kinematicsGeodeticFieldLocationUncertaintyEnu)
}

// SetVelocityEnuMPerS sets the VelocityEnuMPerS field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (k *KinematicsGeodetic) SetVelocityEnuMPerS(velocityEnuMPerS *Vec3) {
	k.VelocityEnuMPerS = velocityEnuMPerS
	k.require(kinematicsGeodeticFieldVelocityEnuMPerS)
}

// SetVelocityUncertaintyEnu sets the VelocityUncertaintyEnu field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (k *KinematicsGeodetic) SetVelocityUncertaintyEnu(velocityUncertaintyEnu *TMat3) {
	k.VelocityUncertaintyEnu = velocityUncertaintyEnu
	k.require(kinematicsGeodeticFieldVelocityUncertaintyEnu)
}

// SetAccelerationMPerS2 sets the AccelerationMPerS2 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (k *KinematicsGeodetic) SetAccelerationMPerS2(accelerationMPerS2 *Vec3) {
	k.AccelerationMPerS2 = accelerationMPerS2
	k.require(kinematicsGeodeticFieldAccelerationMPerS2)
}

// SetAttitudeEnu sets the AttitudeEnu field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (k *KinematicsGeodetic) SetAttitudeEnu(attitudeEnu *Quaternion) {
	k.AttitudeEnu = attitudeEnu
	k.require(kinematicsGeodeticFieldAttitudeEnu)
}

// SetMeasurementTime sets the MeasurementTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (k *KinematicsGeodetic) SetMeasurementTime(measurementTime *time.Time) {
	k.MeasurementTime = measurementTime
	k.require(kinematicsGeodeticFieldMeasurementTime)
}

func (k *KinematicsGeodetic) UnmarshalJSON(data []byte) error {
	type embed KinematicsGeodetic
	var unmarshaler = struct {
		embed
		MeasurementTime *internal.DateTime `json:"measurementTime,omitempty"`
	}{
		embed: embed(*k),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*k = KinematicsGeodetic(unmarshaler.embed)
	k.MeasurementTime = unmarshaler.MeasurementTime.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *k)
	if err != nil {
		return err
	}
	k.extraProperties = extraProperties
	k.rawJSON = json.RawMessage(data)
	return nil
}

func (k *KinematicsGeodetic) MarshalJSON() ([]byte, error) {
	type embed KinematicsGeodetic
	var marshaler = struct {
		embed
		MeasurementTime *internal.DateTime `json:"measurementTime,omitempty"`
	}{
		embed:           embed(*k),
		MeasurementTime: internal.NewOptionalDateTime(k.MeasurementTime),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, k.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (k *KinematicsGeodetic) String() string {
	if k == nil {
		return "<nil>"
	}
	if len(k.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(k.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(k); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", k)
}

var (
	lineOfBearingFieldAngleOfArrival = big.NewInt(1 << 0)
	lineOfBearingFieldRangeEstimateM = big.NewInt(1 << 1)
	lineOfBearingFieldMaxRangeM      = big.NewInt(1 << 2)
)

// A line of bearing of a signal.
type LineOfBearing struct {
	// The direction pointing from this entity to the detection
	AngleOfArrival *AngleOfArrival `json:"angleOfArrival,omitempty" url:"angleOfArrival,omitempty"`
	// The estimated distance of the detection
	RangeEstimateM *Measurement `json:"rangeEstimateM,omitempty" url:"rangeEstimateM,omitempty"`
	// The maximum distance of the detection
	MaxRangeM *Measurement `json:"maxRangeM,omitempty" url:"maxRangeM,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *LineOfBearing) GetAngleOfArrival() *AngleOfArrival {
	if l == nil {
		return nil
	}
	return l.AngleOfArrival
}

func (l *LineOfBearing) GetRangeEstimateM() *Measurement {
	if l == nil {
		return nil
	}
	return l.RangeEstimateM
}

func (l *LineOfBearing) GetMaxRangeM() *Measurement {
	if l == nil {
		return nil
	}
	return l.MaxRangeM
}

func (l *LineOfBearing) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *LineOfBearing) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetAngleOfArrival sets the AngleOfArrival field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LineOfBearing) SetAngleOfArrival(angleOfArrival *AngleOfArrival) {
	l.AngleOfArrival = angleOfArrival
	l.require(lineOfBearingFieldAngleOfArrival)
}

// SetRangeEstimateM sets the RangeEstimateM field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LineOfBearing) SetRangeEstimateM(rangeEstimateM *Measurement) {
	l.RangeEstimateM = rangeEstimateM
	l.require(lineOfBearingFieldRangeEstimateM)
}

// SetMaxRangeM sets the MaxRangeM field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LineOfBearing) SetMaxRangeM(maxRangeM *Measurement) {
	l.MaxRangeM = maxRangeM
	l.require(lineOfBearingFieldMaxRangeM)
}

func (l *LineOfBearing) UnmarshalJSON(data []byte) error {
	type unmarshaler LineOfBearing
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = LineOfBearing(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *LineOfBearing) MarshalJSON() ([]byte, error) {
	type embed LineOfBearing
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *LineOfBearing) String() string {
	if l == nil {
		return "<nil>"
	}
	if len(l.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(l.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(l); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", l)
}

var (
	linearRingFieldPositions = big.NewInt(1 << 0)
)

// A closed ring of points. The first and last point must be the same.
type LinearRing struct {
	Positions []*GeoPolygonPosition `json:"positions,omitempty" url:"positions,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *LinearRing) GetPositions() []*GeoPolygonPosition {
	if l == nil {
		return nil
	}
	return l.Positions
}

func (l *LinearRing) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *LinearRing) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetPositions sets the Positions field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LinearRing) SetPositions(positions []*GeoPolygonPosition) {
	l.Positions = positions
	l.require(linearRingFieldPositions)
}

func (l *LinearRing) UnmarshalJSON(data []byte) error {
	type unmarshaler LinearRing
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = LinearRing(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *LinearRing) MarshalJSON() ([]byte, error) {
	type embed LinearRing
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *LinearRing) String() string {
	if l == nil {
		return "<nil>"
	}
	if len(l.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(l.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(l); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", l)
}

var (
	llaFieldLon               = big.NewInt(1 << 0)
	llaFieldLat               = big.NewInt(1 << 1)
	llaFieldAlt               = big.NewInt(1 << 2)
	llaFieldIs2D              = big.NewInt(1 << 3)
	llaFieldAltitudeReference = big.NewInt(1 << 4)
)

type Lla struct {
	Lon  *float64 `json:"lon,omitempty" url:"lon,omitempty"`
	Lat  *float64 `json:"lat,omitempty" url:"lat,omitempty"`
	Alt  *float64 `json:"alt,omitempty" url:"alt,omitempty"`
	Is2D *bool    `json:"is2d,omitempty" url:"is2d,omitempty"`
	// Meaning of alt.
	//
	//	altitude in meters above either WGS84 or EGM96, use altitude_reference to
	//	determine what zero means.
	AltitudeReference *LlaAltitudeReference `json:"altitudeReference,omitempty" url:"altitudeReference,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *Lla) GetLon() *float64 {
	if l == nil {
		return nil
	}
	return l.Lon
}

func (l *Lla) GetLat() *float64 {
	if l == nil {
		return nil
	}
	return l.Lat
}

func (l *Lla) GetAlt() *float64 {
	if l == nil {
		return nil
	}
	return l.Alt
}

func (l *Lla) GetIs2D() *bool {
	if l == nil {
		return nil
	}
	return l.Is2D
}

func (l *Lla) GetAltitudeReference() *LlaAltitudeReference {
	if l == nil {
		return nil
	}
	return l.AltitudeReference
}

func (l *Lla) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *Lla) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLon sets the Lon field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *Lla) SetLon(lon *float64) {
	l.Lon = lon
	l.require(llaFieldLon)
}

// SetLat sets the Lat field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *Lla) SetLat(lat *float64) {
	l.Lat = lat
	l.require(llaFieldLat)
}

// SetAlt sets the Alt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *Lla) SetAlt(alt *float64) {
	l.Alt = alt
	l.require(llaFieldAlt)
}

// SetIs2D sets the Is2D field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *Lla) SetIs2D(is2D *bool) {
	l.Is2D = is2D
	l.require(llaFieldIs2D)
}

// SetAltitudeReference sets the AltitudeReference field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *Lla) SetAltitudeReference(altitudeReference *LlaAltitudeReference) {
	l.AltitudeReference = altitudeReference
	l.require(llaFieldAltitudeReference)
}

func (l *Lla) UnmarshalJSON(data []byte) error {
	type unmarshaler Lla
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = Lla(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *Lla) MarshalJSON() ([]byte, error) {
	type embed Lla
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *Lla) String() string {
	if l == nil {
		return "<nil>"
	}
	if len(l.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(l.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(l); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", l)
}

// Meaning of alt.
//
//	altitude in meters above either WGS84 or EGM96, use altitude_reference to
//	determine what zero means.
type LlaAltitudeReference string

const (
	LlaAltitudeReferenceAltitudeReferenceInvalid          LlaAltitudeReference = "ALTITUDE_REFERENCE_INVALID"
	LlaAltitudeReferenceAltitudeReferenceHeightAboveWgs84 LlaAltitudeReference = "ALTITUDE_REFERENCE_HEIGHT_ABOVE_WGS84"
	LlaAltitudeReferenceAltitudeReferenceHeightAboveEgm96 LlaAltitudeReference = "ALTITUDE_REFERENCE_HEIGHT_ABOVE_EGM96"
	LlaAltitudeReferenceAltitudeReferenceUnknown          LlaAltitudeReference = "ALTITUDE_REFERENCE_UNKNOWN"
	LlaAltitudeReferenceAltitudeReferenceBarometric       LlaAltitudeReference = "ALTITUDE_REFERENCE_BAROMETRIC"
	LlaAltitudeReferenceAltitudeReferenceAboveSeaFloor    LlaAltitudeReference = "ALTITUDE_REFERENCE_ABOVE_SEA_FLOOR"
	LlaAltitudeReferenceAltitudeReferenceBelowSeaSurface  LlaAltitudeReference = "ALTITUDE_REFERENCE_BELOW_SEA_SURFACE"
)

func NewLlaAltitudeReferenceFromString(s string) (LlaAltitudeReference, error) {
	switch s {
	case "ALTITUDE_REFERENCE_INVALID":
		return LlaAltitudeReferenceAltitudeReferenceInvalid, nil
	case "ALTITUDE_REFERENCE_HEIGHT_ABOVE_WGS84":
		return LlaAltitudeReferenceAltitudeReferenceHeightAboveWgs84, nil
	case "ALTITUDE_REFERENCE_HEIGHT_ABOVE_EGM96":
		return LlaAltitudeReferenceAltitudeReferenceHeightAboveEgm96, nil
	case "ALTITUDE_REFERENCE_UNKNOWN":
		return LlaAltitudeReferenceAltitudeReferenceUnknown, nil
	case "ALTITUDE_REFERENCE_BAROMETRIC":
		return LlaAltitudeReferenceAltitudeReferenceBarometric, nil
	case "ALTITUDE_REFERENCE_ABOVE_SEA_FLOOR":
		return LlaAltitudeReferenceAltitudeReferenceAboveSeaFloor, nil
	case "ALTITUDE_REFERENCE_BELOW_SEA_SURFACE":
		return LlaAltitudeReferenceAltitudeReferenceBelowSeaSurface, nil
	}
	var t LlaAltitudeReference
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l LlaAltitudeReference) Ptr() *LlaAltitudeReference {
	return &l
}

var (
	locationFieldPosition     = big.NewInt(1 << 0)
	locationFieldVelocityEnu  = big.NewInt(1 << 1)
	locationFieldSpeedMps     = big.NewInt(1 << 2)
	locationFieldAcceleration = big.NewInt(1 << 3)
	locationFieldAttitudeEnu  = big.NewInt(1 << 4)
)

// Available for Entities that have a single or primary Location.
type Location struct {
	// see Position definition for details.
	Position *Position `json:"position,omitempty" url:"position,omitempty"`
	// Velocity in an ENU reference frame centered on the corresponding position. All units are meters per second.
	VelocityEnu *Enu `json:"velocityEnu,omitempty" url:"velocityEnu,omitempty"`
	// Speed is the magnitude of velocity_enu vector [sqrt(e^2 + n^2 + u^2)] when present, measured in m/s.
	SpeedMps *float64 `json:"speedMps,omitempty" url:"speedMps,omitempty"`
	// The entity's acceleration in meters/s^2.
	Acceleration *Enu `json:"acceleration,omitempty" url:"acceleration,omitempty"`
	// quaternion to translate from entity body frame to it's ENU frame
	AttitudeEnu *Quaternion `json:"attitudeEnu,omitempty" url:"attitudeEnu,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *Location) GetPosition() *Position {
	if l == nil {
		return nil
	}
	return l.Position
}

func (l *Location) GetVelocityEnu() *Enu {
	if l == nil {
		return nil
	}
	return l.VelocityEnu
}

func (l *Location) GetSpeedMps() *float64 {
	if l == nil {
		return nil
	}
	return l.SpeedMps
}

func (l *Location) GetAcceleration() *Enu {
	if l == nil {
		return nil
	}
	return l.Acceleration
}

func (l *Location) GetAttitudeEnu() *Quaternion {
	if l == nil {
		return nil
	}
	return l.AttitudeEnu
}

func (l *Location) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *Location) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetPosition sets the Position field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *Location) SetPosition(position *Position) {
	l.Position = position
	l.require(locationFieldPosition)
}

// SetVelocityEnu sets the VelocityEnu field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *Location) SetVelocityEnu(velocityEnu *Enu) {
	l.VelocityEnu = velocityEnu
	l.require(locationFieldVelocityEnu)
}

// SetSpeedMps sets the SpeedMps field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *Location) SetSpeedMps(speedMps *float64) {
	l.SpeedMps = speedMps
	l.require(locationFieldSpeedMps)
}

// SetAcceleration sets the Acceleration field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *Location) SetAcceleration(acceleration *Enu) {
	l.Acceleration = acceleration
	l.require(locationFieldAcceleration)
}

// SetAttitudeEnu sets the AttitudeEnu field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *Location) SetAttitudeEnu(attitudeEnu *Quaternion) {
	l.AttitudeEnu = attitudeEnu
	l.require(locationFieldAttitudeEnu)
}

func (l *Location) UnmarshalJSON(data []byte) error {
	type unmarshaler Location
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = Location(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *Location) MarshalJSON() ([]byte, error) {
	type embed Location
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *Location) String() string {
	if l == nil {
		return "<nil>"
	}
	if len(l.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(l.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(l); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", l)
}

var (
	locationGeocentricEcefFieldXMeters = big.NewInt(1 << 0)
	locationGeocentricEcefFieldYMeters = big.NewInt(1 << 1)
	locationGeocentricEcefFieldZMeters = big.NewInt(1 << 2)
)

// Location measurement in reference to the center of the earth using the ECEF
//
//	coordinate system. This is in the WGS84 coordinate frame.
type LocationGeocentricEcef struct {
	// The plane of the equator, passing through extending from 90°W longitude (negative)
	//
	//	to 90°E longitude (positive).
	XMeters *float64 `json:"xMeters,omitempty" url:"xMeters,omitempty"`
	// The plane of the equator, passing through the origin and extending from 180° longitude
	//
	//	(negative) to the prime meridian.
	YMeters *float64 `json:"yMeters,omitempty" url:"yMeters,omitempty"`
	// The line between the North and South Poles, with positive values increasing northward.
	ZMeters *float64 `json:"zMeters,omitempty" url:"zMeters,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *LocationGeocentricEcef) GetXMeters() *float64 {
	if l == nil {
		return nil
	}
	return l.XMeters
}

func (l *LocationGeocentricEcef) GetYMeters() *float64 {
	if l == nil {
		return nil
	}
	return l.YMeters
}

func (l *LocationGeocentricEcef) GetZMeters() *float64 {
	if l == nil {
		return nil
	}
	return l.ZMeters
}

func (l *LocationGeocentricEcef) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *LocationGeocentricEcef) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetXMeters sets the XMeters field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LocationGeocentricEcef) SetXMeters(xMeters *float64) {
	l.XMeters = xMeters
	l.require(locationGeocentricEcefFieldXMeters)
}

// SetYMeters sets the YMeters field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LocationGeocentricEcef) SetYMeters(yMeters *float64) {
	l.YMeters = yMeters
	l.require(locationGeocentricEcefFieldYMeters)
}

// SetZMeters sets the ZMeters field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LocationGeocentricEcef) SetZMeters(zMeters *float64) {
	l.ZMeters = zMeters
	l.require(locationGeocentricEcefFieldZMeters)
}

func (l *LocationGeocentricEcef) UnmarshalJSON(data []byte) error {
	type unmarshaler LocationGeocentricEcef
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = LocationGeocentricEcef(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *LocationGeocentricEcef) MarshalJSON() ([]byte, error) {
	type embed LocationGeocentricEcef
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *LocationGeocentricEcef) String() string {
	if l == nil {
		return "<nil>"
	}
	if len(l.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(l.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(l); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", l)
}

var (
	locationGeodeticFieldLatitudeDegrees      = big.NewInt(1 << 0)
	locationGeodeticFieldLongitudeDegrees     = big.NewInt(1 << 1)
	locationGeodeticFieldUniversalAltitudeHae = big.NewInt(1 << 2)
	locationGeodeticFieldAdditionalAltitudes  = big.NewInt(1 << 3)
)

// Geodetic location measurement in reference to the WGS84 ellipsoid. This also optionally
//
//	provides other altitude reference frames.
type LocationGeodetic struct {
	// WGS84 latitude in decimal degrees.
	LatitudeDegrees *float64 `json:"latitudeDegrees,omitempty" url:"latitudeDegrees,omitempty"`
	// WGS84 longitude in decimal degrees.
	LongitudeDegrees *float64 `json:"longitudeDegrees,omitempty" url:"longitudeDegrees,omitempty"`
	// Altitude measurement in reference to the WGS84 defined ellipsoid. This is expected to
	//
	//	always be set if an altitude measurement is available and should be derived from the
	//	most accurate altitude measurement available. If this is a 2D measurement, then this
	//	message should not be set. If you are unable to calculate this value, then this
	//	message should also not be set.
	UniversalAltitudeHae *AltitudeAboveWgs84Ellipsoid `json:"universalAltitudeHae,omitempty" url:"universalAltitudeHae,omitempty"`
	// This allows for multiple additional altitudes to be conveyed.
	//
	//	e.g. Barometric Pressure and Radar Altimeter readings
	//	for an aircraft
	AdditionalAltitudes []*Altitude `json:"additionalAltitudes,omitempty" url:"additionalAltitudes,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *LocationGeodetic) GetLatitudeDegrees() *float64 {
	if l == nil {
		return nil
	}
	return l.LatitudeDegrees
}

func (l *LocationGeodetic) GetLongitudeDegrees() *float64 {
	if l == nil {
		return nil
	}
	return l.LongitudeDegrees
}

func (l *LocationGeodetic) GetUniversalAltitudeHae() *AltitudeAboveWgs84Ellipsoid {
	if l == nil {
		return nil
	}
	return l.UniversalAltitudeHae
}

func (l *LocationGeodetic) GetAdditionalAltitudes() []*Altitude {
	if l == nil {
		return nil
	}
	return l.AdditionalAltitudes
}

func (l *LocationGeodetic) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *LocationGeodetic) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLatitudeDegrees sets the LatitudeDegrees field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LocationGeodetic) SetLatitudeDegrees(latitudeDegrees *float64) {
	l.LatitudeDegrees = latitudeDegrees
	l.require(locationGeodeticFieldLatitudeDegrees)
}

// SetLongitudeDegrees sets the LongitudeDegrees field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LocationGeodetic) SetLongitudeDegrees(longitudeDegrees *float64) {
	l.LongitudeDegrees = longitudeDegrees
	l.require(locationGeodeticFieldLongitudeDegrees)
}

// SetUniversalAltitudeHae sets the UniversalAltitudeHae field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LocationGeodetic) SetUniversalAltitudeHae(universalAltitudeHae *AltitudeAboveWgs84Ellipsoid) {
	l.UniversalAltitudeHae = universalAltitudeHae
	l.require(locationGeodeticFieldUniversalAltitudeHae)
}

// SetAdditionalAltitudes sets the AdditionalAltitudes field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LocationGeodetic) SetAdditionalAltitudes(additionalAltitudes []*Altitude) {
	l.AdditionalAltitudes = additionalAltitudes
	l.require(locationGeodeticFieldAdditionalAltitudes)
}

func (l *LocationGeodetic) UnmarshalJSON(data []byte) error {
	type unmarshaler LocationGeodetic
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = LocationGeodetic(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *LocationGeodetic) MarshalJSON() ([]byte, error) {
	type embed LocationGeodetic
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *LocationGeodetic) String() string {
	if l == nil {
		return "<nil>"
	}
	if len(l.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(l.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(l); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", l)
}

var (
	locationUncertaintyFieldPositionEnuCov       = big.NewInt(1 << 0)
	locationUncertaintyFieldVelocityEnuCov       = big.NewInt(1 << 1)
	locationUncertaintyFieldPositionErrorEllipse = big.NewInt(1 << 2)
)

// Uncertainty of entity position and velocity, if available.
type LocationUncertainty struct {
	// Positional covariance represented by the upper triangle of the covariance matrix. It is valid to populate
	//
	//	only the diagonal of the matrix if the full covariance matrix is unknown.
	PositionEnuCov *EntityManagerTMat3 `json:"positionEnuCov,omitempty" url:"positionEnuCov,omitempty"`
	// Velocity covariance represented by the upper triangle of the covariance matrix. It is valid to populate
	//
	//	only the diagonal of the matrix if the full covariance matrix is unknown.
	VelocityEnuCov *EntityManagerTMat3 `json:"velocityEnuCov,omitempty" url:"velocityEnuCov,omitempty"`
	// An ellipse that describes the certainty probability and error boundary for a given geolocation.
	PositionErrorEllipse *ErrorEllipse `json:"positionErrorEllipse,omitempty" url:"positionErrorEllipse,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *LocationUncertainty) GetPositionEnuCov() *EntityManagerTMat3 {
	if l == nil {
		return nil
	}
	return l.PositionEnuCov
}

func (l *LocationUncertainty) GetVelocityEnuCov() *EntityManagerTMat3 {
	if l == nil {
		return nil
	}
	return l.VelocityEnuCov
}

func (l *LocationUncertainty) GetPositionErrorEllipse() *ErrorEllipse {
	if l == nil {
		return nil
	}
	return l.PositionErrorEllipse
}

func (l *LocationUncertainty) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *LocationUncertainty) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetPositionEnuCov sets the PositionEnuCov field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LocationUncertainty) SetPositionEnuCov(positionEnuCov *EntityManagerTMat3) {
	l.PositionEnuCov = positionEnuCov
	l.require(locationUncertaintyFieldPositionEnuCov)
}

// SetVelocityEnuCov sets the VelocityEnuCov field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LocationUncertainty) SetVelocityEnuCov(velocityEnuCov *EntityManagerTMat3) {
	l.VelocityEnuCov = velocityEnuCov
	l.require(locationUncertaintyFieldVelocityEnuCov)
}

// SetPositionErrorEllipse sets the PositionErrorEllipse field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LocationUncertainty) SetPositionErrorEllipse(positionErrorEllipse *ErrorEllipse) {
	l.PositionErrorEllipse = positionErrorEllipse
	l.require(locationUncertaintyFieldPositionErrorEllipse)
}

func (l *LocationUncertainty) UnmarshalJSON(data []byte) error {
	type unmarshaler LocationUncertainty
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = LocationUncertainty(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *LocationUncertainty) MarshalJSON() ([]byte, error) {
	type embed LocationUncertainty
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *LocationUncertainty) String() string {
	if l == nil {
		return "<nil>"
	}
	if len(l.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(l.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(l); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", l)
}

var (
	meanKeplerianElementsFieldEpoch              = big.NewInt(1 << 0)
	meanKeplerianElementsFieldSemiMajorAxisKm    = big.NewInt(1 << 1)
	meanKeplerianElementsFieldMeanMotion         = big.NewInt(1 << 2)
	meanKeplerianElementsFieldEccentricity       = big.NewInt(1 << 3)
	meanKeplerianElementsFieldInclinationDeg     = big.NewInt(1 << 4)
	meanKeplerianElementsFieldRaOfAscNodeDeg     = big.NewInt(1 << 5)
	meanKeplerianElementsFieldArgOfPericenterDeg = big.NewInt(1 << 6)
	meanKeplerianElementsFieldMeanAnomalyDeg     = big.NewInt(1 << 7)
	meanKeplerianElementsFieldGm                 = big.NewInt(1 << 8)
)

type MeanKeplerianElements struct {
	// UTC time of validity
	Epoch *time.Time `json:"epoch,omitempty" url:"epoch,omitempty"`
	// Preferred: semi major axis in kilometers
	SemiMajorAxisKm *float64 `json:"semiMajorAxisKm,omitempty" url:"semiMajorAxisKm,omitempty"`
	// If using SGP/SGP4, provide the Keplerian Mean Motion in revolutions per day
	MeanMotion   *float64 `json:"meanMotion,omitempty" url:"meanMotion,omitempty"`
	Eccentricity *float64 `json:"eccentricity,omitempty" url:"eccentricity,omitempty"`
	// Angle of inclination in deg
	InclinationDeg *float64 `json:"inclinationDeg,omitempty" url:"inclinationDeg,omitempty"`
	// Right ascension of the ascending node in deg
	RaOfAscNodeDeg *float64 `json:"raOfAscNodeDeg,omitempty" url:"raOfAscNodeDeg,omitempty"`
	// Argument of pericenter in deg
	ArgOfPericenterDeg *float64 `json:"argOfPericenterDeg,omitempty" url:"argOfPericenterDeg,omitempty"`
	// Mean anomaly in deg
	MeanAnomalyDeg *float64 `json:"meanAnomalyDeg,omitempty" url:"meanAnomalyDeg,omitempty"`
	// Optional: gravitational coefficient (Gravitational Constant x central mass) in kg^3 / s^2
	Gm *float64 `json:"gm,omitempty" url:"gm,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (m *MeanKeplerianElements) GetEpoch() *time.Time {
	if m == nil {
		return nil
	}
	return m.Epoch
}

func (m *MeanKeplerianElements) GetSemiMajorAxisKm() *float64 {
	if m == nil {
		return nil
	}
	return m.SemiMajorAxisKm
}

func (m *MeanKeplerianElements) GetMeanMotion() *float64 {
	if m == nil {
		return nil
	}
	return m.MeanMotion
}

func (m *MeanKeplerianElements) GetEccentricity() *float64 {
	if m == nil {
		return nil
	}
	return m.Eccentricity
}

func (m *MeanKeplerianElements) GetInclinationDeg() *float64 {
	if m == nil {
		return nil
	}
	return m.InclinationDeg
}

func (m *MeanKeplerianElements) GetRaOfAscNodeDeg() *float64 {
	if m == nil {
		return nil
	}
	return m.RaOfAscNodeDeg
}

func (m *MeanKeplerianElements) GetArgOfPericenterDeg() *float64 {
	if m == nil {
		return nil
	}
	return m.ArgOfPericenterDeg
}

func (m *MeanKeplerianElements) GetMeanAnomalyDeg() *float64 {
	if m == nil {
		return nil
	}
	return m.MeanAnomalyDeg
}

func (m *MeanKeplerianElements) GetGm() *float64 {
	if m == nil {
		return nil
	}
	return m.Gm
}

func (m *MeanKeplerianElements) GetExtraProperties() map[string]interface{} {
	if m == nil {
		return nil
	}
	return m.extraProperties
}

func (m *MeanKeplerianElements) require(field *big.Int) {
	next := new(big.Int)
	if m.explicitFields != nil {
		next.Set(m.explicitFields)
	}
	next.Or(next, field)
	m.explicitFields = next
}

// SetEpoch sets the Epoch field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *MeanKeplerianElements) SetEpoch(epoch *time.Time) {
	m.Epoch = epoch
	m.require(meanKeplerianElementsFieldEpoch)
}

// SetSemiMajorAxisKm sets the SemiMajorAxisKm field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *MeanKeplerianElements) SetSemiMajorAxisKm(semiMajorAxisKm *float64) {
	m.SemiMajorAxisKm = semiMajorAxisKm
	m.require(meanKeplerianElementsFieldSemiMajorAxisKm)
}

// SetMeanMotion sets the MeanMotion field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *MeanKeplerianElements) SetMeanMotion(meanMotion *float64) {
	m.MeanMotion = meanMotion
	m.require(meanKeplerianElementsFieldMeanMotion)
}

// SetEccentricity sets the Eccentricity field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *MeanKeplerianElements) SetEccentricity(eccentricity *float64) {
	m.Eccentricity = eccentricity
	m.require(meanKeplerianElementsFieldEccentricity)
}

// SetInclinationDeg sets the InclinationDeg field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *MeanKeplerianElements) SetInclinationDeg(inclinationDeg *float64) {
	m.InclinationDeg = inclinationDeg
	m.require(meanKeplerianElementsFieldInclinationDeg)
}

// SetRaOfAscNodeDeg sets the RaOfAscNodeDeg field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *MeanKeplerianElements) SetRaOfAscNodeDeg(raOfAscNodeDeg *float64) {
	m.RaOfAscNodeDeg = raOfAscNodeDeg
	m.require(meanKeplerianElementsFieldRaOfAscNodeDeg)
}

// SetArgOfPericenterDeg sets the ArgOfPericenterDeg field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *MeanKeplerianElements) SetArgOfPericenterDeg(argOfPericenterDeg *float64) {
	m.ArgOfPericenterDeg = argOfPericenterDeg
	m.require(meanKeplerianElementsFieldArgOfPericenterDeg)
}

// SetMeanAnomalyDeg sets the MeanAnomalyDeg field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *MeanKeplerianElements) SetMeanAnomalyDeg(meanAnomalyDeg *float64) {
	m.MeanAnomalyDeg = meanAnomalyDeg
	m.require(meanKeplerianElementsFieldMeanAnomalyDeg)
}

// SetGm sets the Gm field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *MeanKeplerianElements) SetGm(gm *float64) {
	m.Gm = gm
	m.require(meanKeplerianElementsFieldGm)
}

func (m *MeanKeplerianElements) UnmarshalJSON(data []byte) error {
	type embed MeanKeplerianElements
	var unmarshaler = struct {
		embed
		Epoch *internal.DateTime `json:"epoch,omitempty"`
	}{
		embed: embed(*m),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*m = MeanKeplerianElements(unmarshaler.embed)
	m.Epoch = unmarshaler.Epoch.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *m)
	if err != nil {
		return err
	}
	m.extraProperties = extraProperties
	m.rawJSON = json.RawMessage(data)
	return nil
}

func (m *MeanKeplerianElements) MarshalJSON() ([]byte, error) {
	type embed MeanKeplerianElements
	var marshaler = struct {
		embed
		Epoch *internal.DateTime `json:"epoch,omitempty"`
	}{
		embed: embed(*m),
		Epoch: internal.NewOptionalDateTime(m.Epoch),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, m.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (m *MeanKeplerianElements) String() string {
	if m == nil {
		return "<nil>"
	}
	if len(m.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(m.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(m); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", m)
}

var (
	measurementFieldValue = big.NewInt(1 << 0)
	measurementFieldSigma = big.NewInt(1 << 1)
)

// A component that describes some measured value with error.
type Measurement struct {
	// The value of the measurement.
	Value *float64 `json:"value,omitempty" url:"value,omitempty"`
	// Estimated one standard deviation in same unit as the value.
	Sigma *float64 `json:"sigma,omitempty" url:"sigma,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (m *Measurement) GetValue() *float64 {
	if m == nil {
		return nil
	}
	return m.Value
}

func (m *Measurement) GetSigma() *float64 {
	if m == nil {
		return nil
	}
	return m.Sigma
}

func (m *Measurement) GetExtraProperties() map[string]interface{} {
	if m == nil {
		return nil
	}
	return m.extraProperties
}

func (m *Measurement) require(field *big.Int) {
	next := new(big.Int)
	if m.explicitFields != nil {
		next.Set(m.explicitFields)
	}
	next.Or(next, field)
	m.explicitFields = next
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *Measurement) SetValue(value *float64) {
	m.Value = value
	m.require(measurementFieldValue)
}

// SetSigma sets the Sigma field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *Measurement) SetSigma(sigma *float64) {
	m.Sigma = sigma
	m.require(measurementFieldSigma)
}

func (m *Measurement) UnmarshalJSON(data []byte) error {
	type unmarshaler Measurement
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*m = Measurement(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *m)
	if err != nil {
		return err
	}
	m.extraProperties = extraProperties
	m.rawJSON = json.RawMessage(data)
	return nil
}

func (m *Measurement) MarshalJSON() ([]byte, error) {
	type embed Measurement
	var marshaler = struct {
		embed
	}{
		embed: embed(*m),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, m.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (m *Measurement) String() string {
	if m == nil {
		return "<nil>"
	}
	if len(m.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(m.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(m); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", m)
}

var (
	mediaFieldMedia = big.NewInt(1 << 0)
)

// Media associated with an entity.
type Media struct {
	Media []*MediaItem `json:"media,omitempty" url:"media,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (m *Media) GetMedia() []*MediaItem {
	if m == nil {
		return nil
	}
	return m.Media
}

func (m *Media) GetExtraProperties() map[string]interface{} {
	if m == nil {
		return nil
	}
	return m.extraProperties
}

func (m *Media) require(field *big.Int) {
	next := new(big.Int)
	if m.explicitFields != nil {
		next.Set(m.explicitFields)
	}
	next.Or(next, field)
	m.explicitFields = next
}

// SetMedia sets the Media field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *Media) SetMedia(media []*MediaItem) {
	m.Media = media
	m.require(mediaFieldMedia)
}

func (m *Media) UnmarshalJSON(data []byte) error {
	type unmarshaler Media
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*m = Media(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *m)
	if err != nil {
		return err
	}
	m.extraProperties = extraProperties
	m.rawJSON = json.RawMessage(data)
	return nil
}

func (m *Media) MarshalJSON() ([]byte, error) {
	type embed Media
	var marshaler = struct {
		embed
	}{
		embed: embed(*m),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, m.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (m *Media) String() string {
	if m == nil {
		return "<nil>"
	}
	if len(m.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(m.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(m); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", m)
}

var (
	mediaItemFieldItemIdentifier = big.NewInt(1 << 0)
	mediaItemFieldType           = big.NewInt(1 << 1)
	mediaItemFieldRelativePath   = big.NewInt(1 << 2)
)

type MediaItem struct {
	// A unique identifier for this mediaItem.
	ItemIdentifier *string `json:"itemIdentifier,omitempty" url:"itemIdentifier,omitempty"`
	// The type of media for this item.
	Type *MediaItemType `json:"type,omitempty" url:"type,omitempty"`
	// The path, relative to the environment base URL, where media related to an entity can be accessed
	RelativePath *string `json:"relativePath,omitempty" url:"relativePath,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (m *MediaItem) GetItemIdentifier() *string {
	if m == nil {
		return nil
	}
	return m.ItemIdentifier
}

func (m *MediaItem) GetType() *MediaItemType {
	if m == nil {
		return nil
	}
	return m.Type
}

func (m *MediaItem) GetRelativePath() *string {
	if m == nil {
		return nil
	}
	return m.RelativePath
}

func (m *MediaItem) GetExtraProperties() map[string]interface{} {
	if m == nil {
		return nil
	}
	return m.extraProperties
}

func (m *MediaItem) require(field *big.Int) {
	next := new(big.Int)
	if m.explicitFields != nil {
		next.Set(m.explicitFields)
	}
	next.Or(next, field)
	m.explicitFields = next
}

// SetItemIdentifier sets the ItemIdentifier field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *MediaItem) SetItemIdentifier(itemIdentifier *string) {
	m.ItemIdentifier = itemIdentifier
	m.require(mediaItemFieldItemIdentifier)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *MediaItem) SetType(type_ *MediaItemType) {
	m.Type = type_
	m.require(mediaItemFieldType)
}

// SetRelativePath sets the RelativePath field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *MediaItem) SetRelativePath(relativePath *string) {
	m.RelativePath = relativePath
	m.require(mediaItemFieldRelativePath)
}

func (m *MediaItem) UnmarshalJSON(data []byte) error {
	type unmarshaler MediaItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*m = MediaItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *m)
	if err != nil {
		return err
	}
	m.extraProperties = extraProperties
	m.rawJSON = json.RawMessage(data)
	return nil
}

func (m *MediaItem) MarshalJSON() ([]byte, error) {
	type embed MediaItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*m),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, m.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (m *MediaItem) String() string {
	if m == nil {
		return "<nil>"
	}
	if len(m.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(m.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(m); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", m)
}

// The type of media for this item.
type MediaItemType string

const (
	MediaItemTypeMediaTypeInvalid MediaItemType = "MEDIA_TYPE_INVALID"
	MediaItemTypeMediaTypeImage   MediaItemType = "MEDIA_TYPE_IMAGE"
	MediaItemTypeMediaTypeVideo   MediaItemType = "MEDIA_TYPE_VIDEO"
)

func NewMediaItemTypeFromString(s string) (MediaItemType, error) {
	switch s {
	case "MEDIA_TYPE_INVALID":
		return MediaItemTypeMediaTypeInvalid, nil
	case "MEDIA_TYPE_IMAGE":
		return MediaItemTypeMediaTypeImage, nil
	case "MEDIA_TYPE_VIDEO":
		return MediaItemTypeMediaTypeVideo, nil
	}
	var t MediaItemType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (m MediaItemType) Ptr() *MediaItemType {
	return &m
}

// A MergedFrom relationship is a uni-directional relationship indicating that this entity is a merged entity whose
//
//	data has at least partially been merged from the related entity.
type MergedFrom struct {

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (m *MergedFrom) GetExtraProperties() map[string]interface{} {
	if m == nil {
		return nil
	}
	return m.extraProperties
}

func (m *MergedFrom) require(field *big.Int) {
	next := new(big.Int)
	if m.explicitFields != nil {
		next.Set(m.explicitFields)
	}
	next.Or(next, field)
	m.explicitFields = next
}

func (m *MergedFrom) UnmarshalJSON(data []byte) error {
	type unmarshaler MergedFrom
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*m = MergedFrom(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *m)
	if err != nil {
		return err
	}
	m.extraProperties = extraProperties
	m.rawJSON = json.RawMessage(data)
	return nil
}

func (m *MergedFrom) MarshalJSON() ([]byte, error) {
	type embed MergedFrom
	var marshaler = struct {
		embed
	}{
		embed: embed(*m),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, m.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (m *MergedFrom) String() string {
	if m == nil {
		return "<nil>"
	}
	if len(m.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(m.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(m); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", m)
}

var (
	milStd2525CFieldSidc = big.NewInt(1 << 0)
)

type MilStd2525C struct {
	Sidc *string `json:"sidc,omitempty" url:"sidc,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (m *MilStd2525C) GetSidc() *string {
	if m == nil {
		return nil
	}
	return m.Sidc
}

func (m *MilStd2525C) GetExtraProperties() map[string]interface{} {
	if m == nil {
		return nil
	}
	return m.extraProperties
}

func (m *MilStd2525C) require(field *big.Int) {
	next := new(big.Int)
	if m.explicitFields != nil {
		next.Set(m.explicitFields)
	}
	next.Or(next, field)
	m.explicitFields = next
}

// SetSidc sets the Sidc field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *MilStd2525C) SetSidc(sidc *string) {
	m.Sidc = sidc
	m.require(milStd2525CFieldSidc)
}

func (m *MilStd2525C) UnmarshalJSON(data []byte) error {
	type unmarshaler MilStd2525C
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*m = MilStd2525C(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *m)
	if err != nil {
		return err
	}
	m.extraProperties = extraProperties
	m.rawJSON = json.RawMessage(data)
	return nil
}

func (m *MilStd2525C) MarshalJSON() ([]byte, error) {
	type embed MilStd2525C
	var marshaler = struct {
		embed
	}{
		embed: embed(*m),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, m.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (m *MilStd2525C) String() string {
	if m == nil {
		return "<nil>"
	}
	if len(m.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(m.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(m); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", m)
}

var (
	milViewFieldDisposition = big.NewInt(1 << 0)
	milViewFieldEnvironment = big.NewInt(1 << 1)
	milViewFieldNationality = big.NewInt(1 << 2)
)

// Provides the disposition, environment, and nationality of an Entity.
type MilView struct {
	Disposition *MilViewDisposition `json:"disposition,omitempty" url:"disposition,omitempty"`
	Environment *MilViewEnvironment `json:"environment,omitempty" url:"environment,omitempty"`
	Nationality *MilViewNationality `json:"nationality,omitempty" url:"nationality,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (m *MilView) GetDisposition() *MilViewDisposition {
	if m == nil {
		return nil
	}
	return m.Disposition
}

func (m *MilView) GetEnvironment() *MilViewEnvironment {
	if m == nil {
		return nil
	}
	return m.Environment
}

func (m *MilView) GetNationality() *MilViewNationality {
	if m == nil {
		return nil
	}
	return m.Nationality
}

func (m *MilView) GetExtraProperties() map[string]interface{} {
	if m == nil {
		return nil
	}
	return m.extraProperties
}

func (m *MilView) require(field *big.Int) {
	next := new(big.Int)
	if m.explicitFields != nil {
		next.Set(m.explicitFields)
	}
	next.Or(next, field)
	m.explicitFields = next
}

// SetDisposition sets the Disposition field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *MilView) SetDisposition(disposition *MilViewDisposition) {
	m.Disposition = disposition
	m.require(milViewFieldDisposition)
}

// SetEnvironment sets the Environment field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *MilView) SetEnvironment(environment *MilViewEnvironment) {
	m.Environment = environment
	m.require(milViewFieldEnvironment)
}

// SetNationality sets the Nationality field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *MilView) SetNationality(nationality *MilViewNationality) {
	m.Nationality = nationality
	m.require(milViewFieldNationality)
}

func (m *MilView) UnmarshalJSON(data []byte) error {
	type unmarshaler MilView
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*m = MilView(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *m)
	if err != nil {
		return err
	}
	m.extraProperties = extraProperties
	m.rawJSON = json.RawMessage(data)
	return nil
}

func (m *MilView) MarshalJSON() ([]byte, error) {
	type embed MilView
	var marshaler = struct {
		embed
	}{
		embed: embed(*m),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, m.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (m *MilView) String() string {
	if m == nil {
		return "<nil>"
	}
	if len(m.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(m.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(m); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", m)
}

type MilViewDisposition string

const (
	MilViewDispositionDispositionUnknown         MilViewDisposition = "DISPOSITION_UNKNOWN"
	MilViewDispositionDispositionFriendly        MilViewDisposition = "DISPOSITION_FRIENDLY"
	MilViewDispositionDispositionHostile         MilViewDisposition = "DISPOSITION_HOSTILE"
	MilViewDispositionDispositionSuspicious      MilViewDisposition = "DISPOSITION_SUSPICIOUS"
	MilViewDispositionDispositionAssumedFriendly MilViewDisposition = "DISPOSITION_ASSUMED_FRIENDLY"
	MilViewDispositionDispositionNeutral         MilViewDisposition = "DISPOSITION_NEUTRAL"
	MilViewDispositionDispositionPending         MilViewDisposition = "DISPOSITION_PENDING"
)

func NewMilViewDispositionFromString(s string) (MilViewDisposition, error) {
	switch s {
	case "DISPOSITION_UNKNOWN":
		return MilViewDispositionDispositionUnknown, nil
	case "DISPOSITION_FRIENDLY":
		return MilViewDispositionDispositionFriendly, nil
	case "DISPOSITION_HOSTILE":
		return MilViewDispositionDispositionHostile, nil
	case "DISPOSITION_SUSPICIOUS":
		return MilViewDispositionDispositionSuspicious, nil
	case "DISPOSITION_ASSUMED_FRIENDLY":
		return MilViewDispositionDispositionAssumedFriendly, nil
	case "DISPOSITION_NEUTRAL":
		return MilViewDispositionDispositionNeutral, nil
	case "DISPOSITION_PENDING":
		return MilViewDispositionDispositionPending, nil
	}
	var t MilViewDisposition
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (m MilViewDisposition) Ptr() *MilViewDisposition {
	return &m
}

type MilViewEnvironment string

const (
	MilViewEnvironmentEnvironmentUnknown    MilViewEnvironment = "ENVIRONMENT_UNKNOWN"
	MilViewEnvironmentEnvironmentAir        MilViewEnvironment = "ENVIRONMENT_AIR"
	MilViewEnvironmentEnvironmentSurface    MilViewEnvironment = "ENVIRONMENT_SURFACE"
	MilViewEnvironmentEnvironmentSubSurface MilViewEnvironment = "ENVIRONMENT_SUB_SURFACE"
	MilViewEnvironmentEnvironmentLand       MilViewEnvironment = "ENVIRONMENT_LAND"
	MilViewEnvironmentEnvironmentSpace      MilViewEnvironment = "ENVIRONMENT_SPACE"
)

func NewMilViewEnvironmentFromString(s string) (MilViewEnvironment, error) {
	switch s {
	case "ENVIRONMENT_UNKNOWN":
		return MilViewEnvironmentEnvironmentUnknown, nil
	case "ENVIRONMENT_AIR":
		return MilViewEnvironmentEnvironmentAir, nil
	case "ENVIRONMENT_SURFACE":
		return MilViewEnvironmentEnvironmentSurface, nil
	case "ENVIRONMENT_SUB_SURFACE":
		return MilViewEnvironmentEnvironmentSubSurface, nil
	case "ENVIRONMENT_LAND":
		return MilViewEnvironmentEnvironmentLand, nil
	case "ENVIRONMENT_SPACE":
		return MilViewEnvironmentEnvironmentSpace, nil
	}
	var t MilViewEnvironment
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (m MilViewEnvironment) Ptr() *MilViewEnvironment {
	return &m
}

type MilViewNationality string

const (
	MilViewNationalityNationalityInvalid                              MilViewNationality = "NATIONALITY_INVALID"
	MilViewNationalityNationalityAlbania                              MilViewNationality = "NATIONALITY_ALBANIA"
	MilViewNationalityNationalityAlgeria                              MilViewNationality = "NATIONALITY_ALGERIA"
	MilViewNationalityNationalityArgentina                            MilViewNationality = "NATIONALITY_ARGENTINA"
	MilViewNationalityNationalityArmenia                              MilViewNationality = "NATIONALITY_ARMENIA"
	MilViewNationalityNationalityAustralia                            MilViewNationality = "NATIONALITY_AUSTRALIA"
	MilViewNationalityNationalityAustria                              MilViewNationality = "NATIONALITY_AUSTRIA"
	MilViewNationalityNationalityAzerbaijan                           MilViewNationality = "NATIONALITY_AZERBAIJAN"
	MilViewNationalityNationalityBelarus                              MilViewNationality = "NATIONALITY_BELARUS"
	MilViewNationalityNationalityBelgium                              MilViewNationality = "NATIONALITY_BELGIUM"
	MilViewNationalityNationalityBolivia                              MilViewNationality = "NATIONALITY_BOLIVIA"
	MilViewNationalityNationalityBosniaAndHerzegovina                 MilViewNationality = "NATIONALITY_BOSNIA_AND_HERZEGOVINA"
	MilViewNationalityNationalityBrazil                               MilViewNationality = "NATIONALITY_BRAZIL"
	MilViewNationalityNationalityBulgaria                             MilViewNationality = "NATIONALITY_BULGARIA"
	MilViewNationalityNationalityCambodia                             MilViewNationality = "NATIONALITY_CAMBODIA"
	MilViewNationalityNationalityCanada                               MilViewNationality = "NATIONALITY_CANADA"
	MilViewNationalityNationalityChile                                MilViewNationality = "NATIONALITY_CHILE"
	MilViewNationalityNationalityChina                                MilViewNationality = "NATIONALITY_CHINA"
	MilViewNationalityNationalityColombia                             MilViewNationality = "NATIONALITY_COLOMBIA"
	MilViewNationalityNationalityCroatia                              MilViewNationality = "NATIONALITY_CROATIA"
	MilViewNationalityNationalityCuba                                 MilViewNationality = "NATIONALITY_CUBA"
	MilViewNationalityNationalityCyprus                               MilViewNationality = "NATIONALITY_CYPRUS"
	MilViewNationalityNationalityCzechRepublic                        MilViewNationality = "NATIONALITY_CZECH_REPUBLIC"
	MilViewNationalityNationalityDemocraticPeoplesRepublicOfKorea     MilViewNationality = "NATIONALITY_DEMOCRATIC_PEOPLES_REPUBLIC_OF_KOREA"
	MilViewNationalityNationalityDenmark                              MilViewNationality = "NATIONALITY_DENMARK"
	MilViewNationalityNationalityDominicanRepublic                    MilViewNationality = "NATIONALITY_DOMINICAN_REPUBLIC"
	MilViewNationalityNationalityEcuador                              MilViewNationality = "NATIONALITY_ECUADOR"
	MilViewNationalityNationalityEgypt                                MilViewNationality = "NATIONALITY_EGYPT"
	MilViewNationalityNationalityEstonia                              MilViewNationality = "NATIONALITY_ESTONIA"
	MilViewNationalityNationalityEthiopia                             MilViewNationality = "NATIONALITY_ETHIOPIA"
	MilViewNationalityNationalityFinland                              MilViewNationality = "NATIONALITY_FINLAND"
	MilViewNationalityNationalityFrance                               MilViewNationality = "NATIONALITY_FRANCE"
	MilViewNationalityNationalityGeorgia                              MilViewNationality = "NATIONALITY_GEORGIA"
	MilViewNationalityNationalityGermany                              MilViewNationality = "NATIONALITY_GERMANY"
	MilViewNationalityNationalityGreece                               MilViewNationality = "NATIONALITY_GREECE"
	MilViewNationalityNationalityGuatemala                            MilViewNationality = "NATIONALITY_GUATEMALA"
	MilViewNationalityNationalityGuinea                               MilViewNationality = "NATIONALITY_GUINEA"
	MilViewNationalityNationalityHungary                              MilViewNationality = "NATIONALITY_HUNGARY"
	MilViewNationalityNationalityIceland                              MilViewNationality = "NATIONALITY_ICELAND"
	MilViewNationalityNationalityIndia                                MilViewNationality = "NATIONALITY_INDIA"
	MilViewNationalityNationalityIndonesia                            MilViewNationality = "NATIONALITY_INDONESIA"
	MilViewNationalityNationalityInternationalRedCross                MilViewNationality = "NATIONALITY_INTERNATIONAL_RED_CROSS"
	MilViewNationalityNationalityIraq                                 MilViewNationality = "NATIONALITY_IRAQ"
	MilViewNationalityNationalityIreland                              MilViewNationality = "NATIONALITY_IRELAND"
	MilViewNationalityNationalityIslamicRepublicOfIran                MilViewNationality = "NATIONALITY_ISLAMIC_REPUBLIC_OF_IRAN"
	MilViewNationalityNationalityIsrael                               MilViewNationality = "NATIONALITY_ISRAEL"
	MilViewNationalityNationalityItaly                                MilViewNationality = "NATIONALITY_ITALY"
	MilViewNationalityNationalityJamaica                              MilViewNationality = "NATIONALITY_JAMAICA"
	MilViewNationalityNationalityJapan                                MilViewNationality = "NATIONALITY_JAPAN"
	MilViewNationalityNationalityJordan                               MilViewNationality = "NATIONALITY_JORDAN"
	MilViewNationalityNationalityKazakhstan                           MilViewNationality = "NATIONALITY_KAZAKHSTAN"
	MilViewNationalityNationalityKuwait                               MilViewNationality = "NATIONALITY_KUWAIT"
	MilViewNationalityNationalityKyrghyzRepublic                      MilViewNationality = "NATIONALITY_KYRGHYZ_REPUBLIC"
	MilViewNationalityNationalityLaoPeoplesDemocraticRepublic         MilViewNationality = "NATIONALITY_LAO_PEOPLES_DEMOCRATIC_REPUBLIC"
	MilViewNationalityNationalityLatvia                               MilViewNationality = "NATIONALITY_LATVIA"
	MilViewNationalityNationalityLebanon                              MilViewNationality = "NATIONALITY_LEBANON"
	MilViewNationalityNationalityLiberia                              MilViewNationality = "NATIONALITY_LIBERIA"
	MilViewNationalityNationalityLithuania                            MilViewNationality = "NATIONALITY_LITHUANIA"
	MilViewNationalityNationalityLuxembourg                           MilViewNationality = "NATIONALITY_LUXEMBOURG"
	MilViewNationalityNationalityMadagascar                           MilViewNationality = "NATIONALITY_MADAGASCAR"
	MilViewNationalityNationalityMalaysia                             MilViewNationality = "NATIONALITY_MALAYSIA"
	MilViewNationalityNationalityMalta                                MilViewNationality = "NATIONALITY_MALTA"
	MilViewNationalityNationalityMexico                               MilViewNationality = "NATIONALITY_MEXICO"
	MilViewNationalityNationalityMoldova                              MilViewNationality = "NATIONALITY_MOLDOVA"
	MilViewNationalityNationalityMontenegro                           MilViewNationality = "NATIONALITY_MONTENEGRO"
	MilViewNationalityNationalityMorocco                              MilViewNationality = "NATIONALITY_MOROCCO"
	MilViewNationalityNationalityMyanmar                              MilViewNationality = "NATIONALITY_MYANMAR"
	MilViewNationalityNationalityNato                                 MilViewNationality = "NATIONALITY_NATO"
	MilViewNationalityNationalityNetherlands                          MilViewNationality = "NATIONALITY_NETHERLANDS"
	MilViewNationalityNationalityNewZealand                           MilViewNationality = "NATIONALITY_NEW_ZEALAND"
	MilViewNationalityNationalityNicaragua                            MilViewNationality = "NATIONALITY_NICARAGUA"
	MilViewNationalityNationalityNigeria                              MilViewNationality = "NATIONALITY_NIGERIA"
	MilViewNationalityNationalityNorway                               MilViewNationality = "NATIONALITY_NORWAY"
	MilViewNationalityNationalityPakistan                             MilViewNationality = "NATIONALITY_PAKISTAN"
	MilViewNationalityNationalityPanama                               MilViewNationality = "NATIONALITY_PANAMA"
	MilViewNationalityNationalityParaguay                             MilViewNationality = "NATIONALITY_PARAGUAY"
	MilViewNationalityNationalityPeru                                 MilViewNationality = "NATIONALITY_PERU"
	MilViewNationalityNationalityPhilippines                          MilViewNationality = "NATIONALITY_PHILIPPINES"
	MilViewNationalityNationalityPoland                               MilViewNationality = "NATIONALITY_POLAND"
	MilViewNationalityNationalityPortugal                             MilViewNationality = "NATIONALITY_PORTUGAL"
	MilViewNationalityNationalityRepublicOfKorea                      MilViewNationality = "NATIONALITY_REPUBLIC_OF_KOREA"
	MilViewNationalityNationalityRomania                              MilViewNationality = "NATIONALITY_ROMANIA"
	MilViewNationalityNationalityRussia                               MilViewNationality = "NATIONALITY_RUSSIA"
	MilViewNationalityNationalitySaudiArabia                          MilViewNationality = "NATIONALITY_SAUDI_ARABIA"
	MilViewNationalityNationalitySenegal                              MilViewNationality = "NATIONALITY_SENEGAL"
	MilViewNationalityNationalitySerbia                               MilViewNationality = "NATIONALITY_SERBIA"
	MilViewNationalityNationalitySingapore                            MilViewNationality = "NATIONALITY_SINGAPORE"
	MilViewNationalityNationalitySlovakia                             MilViewNationality = "NATIONALITY_SLOVAKIA"
	MilViewNationalityNationalitySlovenia                             MilViewNationality = "NATIONALITY_SLOVENIA"
	MilViewNationalityNationalitySouthAfrica                          MilViewNationality = "NATIONALITY_SOUTH_AFRICA"
	MilViewNationalityNationalitySpain                                MilViewNationality = "NATIONALITY_SPAIN"
	MilViewNationalityNationalitySudan                                MilViewNationality = "NATIONALITY_SUDAN"
	MilViewNationalityNationalitySweden                               MilViewNationality = "NATIONALITY_SWEDEN"
	MilViewNationalityNationalitySwitzerland                          MilViewNationality = "NATIONALITY_SWITZERLAND"
	MilViewNationalityNationalitySyrianArabRepublic                   MilViewNationality = "NATIONALITY_SYRIAN_ARAB_REPUBLIC"
	MilViewNationalityNationalityTaiwan                               MilViewNationality = "NATIONALITY_TAIWAN"
	MilViewNationalityNationalityTajikistan                           MilViewNationality = "NATIONALITY_TAJIKISTAN"
	MilViewNationalityNationalityThailand                             MilViewNationality = "NATIONALITY_THAILAND"
	MilViewNationalityNationalityTheFormerYugoslavRepublicOfMacedonia MilViewNationality = "NATIONALITY_THE_FORMER_YUGOSLAV_REPUBLIC_OF_MACEDONIA"
	MilViewNationalityNationalityTunisia                              MilViewNationality = "NATIONALITY_TUNISIA"
	MilViewNationalityNationalityTurkey                               MilViewNationality = "NATIONALITY_TURKEY"
	MilViewNationalityNationalityTurkmenistan                         MilViewNationality = "NATIONALITY_TURKMENISTAN"
	MilViewNationalityNationalityUganda                               MilViewNationality = "NATIONALITY_UGANDA"
	MilViewNationalityNationalityUkraine                              MilViewNationality = "NATIONALITY_UKRAINE"
	MilViewNationalityNationalityUnitedKingdom                        MilViewNationality = "NATIONALITY_UNITED_KINGDOM"
	MilViewNationalityNationalityUnitedNations                        MilViewNationality = "NATIONALITY_UNITED_NATIONS"
	MilViewNationalityNationalityUnitedRepublicOfTanzania             MilViewNationality = "NATIONALITY_UNITED_REPUBLIC_OF_TANZANIA"
	MilViewNationalityNationalityUnitedStatesOfAmerica                MilViewNationality = "NATIONALITY_UNITED_STATES_OF_AMERICA"
	MilViewNationalityNationalityUruguay                              MilViewNationality = "NATIONALITY_URUGUAY"
	MilViewNationalityNationalityUzbekistan                           MilViewNationality = "NATIONALITY_UZBEKISTAN"
	MilViewNationalityNationalityVenezuela                            MilViewNationality = "NATIONALITY_VENEZUELA"
	MilViewNationalityNationalityVietnam                              MilViewNationality = "NATIONALITY_VIETNAM"
	MilViewNationalityNationalityYemen                                MilViewNationality = "NATIONALITY_YEMEN"
	MilViewNationalityNationalityZimbabwe                             MilViewNationality = "NATIONALITY_ZIMBABWE"
)

func NewMilViewNationalityFromString(s string) (MilViewNationality, error) {
	switch s {
	case "NATIONALITY_INVALID":
		return MilViewNationalityNationalityInvalid, nil
	case "NATIONALITY_ALBANIA":
		return MilViewNationalityNationalityAlbania, nil
	case "NATIONALITY_ALGERIA":
		return MilViewNationalityNationalityAlgeria, nil
	case "NATIONALITY_ARGENTINA":
		return MilViewNationalityNationalityArgentina, nil
	case "NATIONALITY_ARMENIA":
		return MilViewNationalityNationalityArmenia, nil
	case "NATIONALITY_AUSTRALIA":
		return MilViewNationalityNationalityAustralia, nil
	case "NATIONALITY_AUSTRIA":
		return MilViewNationalityNationalityAustria, nil
	case "NATIONALITY_AZERBAIJAN":
		return MilViewNationalityNationalityAzerbaijan, nil
	case "NATIONALITY_BELARUS":
		return MilViewNationalityNationalityBelarus, nil
	case "NATIONALITY_BELGIUM":
		return MilViewNationalityNationalityBelgium, nil
	case "NATIONALITY_BOLIVIA":
		return MilViewNationalityNationalityBolivia, nil
	case "NATIONALITY_BOSNIA_AND_HERZEGOVINA":
		return MilViewNationalityNationalityBosniaAndHerzegovina, nil
	case "NATIONALITY_BRAZIL":
		return MilViewNationalityNationalityBrazil, nil
	case "NATIONALITY_BULGARIA":
		return MilViewNationalityNationalityBulgaria, nil
	case "NATIONALITY_CAMBODIA":
		return MilViewNationalityNationalityCambodia, nil
	case "NATIONALITY_CANADA":
		return MilViewNationalityNationalityCanada, nil
	case "NATIONALITY_CHILE":
		return MilViewNationalityNationalityChile, nil
	case "NATIONALITY_CHINA":
		return MilViewNationalityNationalityChina, nil
	case "NATIONALITY_COLOMBIA":
		return MilViewNationalityNationalityColombia, nil
	case "NATIONALITY_CROATIA":
		return MilViewNationalityNationalityCroatia, nil
	case "NATIONALITY_CUBA":
		return MilViewNationalityNationalityCuba, nil
	case "NATIONALITY_CYPRUS":
		return MilViewNationalityNationalityCyprus, nil
	case "NATIONALITY_CZECH_REPUBLIC":
		return MilViewNationalityNationalityCzechRepublic, nil
	case "NATIONALITY_DEMOCRATIC_PEOPLES_REPUBLIC_OF_KOREA":
		return MilViewNationalityNationalityDemocraticPeoplesRepublicOfKorea, nil
	case "NATIONALITY_DENMARK":
		return MilViewNationalityNationalityDenmark, nil
	case "NATIONALITY_DOMINICAN_REPUBLIC":
		return MilViewNationalityNationalityDominicanRepublic, nil
	case "NATIONALITY_ECUADOR":
		return MilViewNationalityNationalityEcuador, nil
	case "NATIONALITY_EGYPT":
		return MilViewNationalityNationalityEgypt, nil
	case "NATIONALITY_ESTONIA":
		return MilViewNationalityNationalityEstonia, nil
	case "NATIONALITY_ETHIOPIA":
		return MilViewNationalityNationalityEthiopia, nil
	case "NATIONALITY_FINLAND":
		return MilViewNationalityNationalityFinland, nil
	case "NATIONALITY_FRANCE":
		return MilViewNationalityNationalityFrance, nil
	case "NATIONALITY_GEORGIA":
		return MilViewNationalityNationalityGeorgia, nil
	case "NATIONALITY_GERMANY":
		return MilViewNationalityNationalityGermany, nil
	case "NATIONALITY_GREECE":
		return MilViewNationalityNationalityGreece, nil
	case "NATIONALITY_GUATEMALA":
		return MilViewNationalityNationalityGuatemala, nil
	case "NATIONALITY_GUINEA":
		return MilViewNationalityNationalityGuinea, nil
	case "NATIONALITY_HUNGARY":
		return MilViewNationalityNationalityHungary, nil
	case "NATIONALITY_ICELAND":
		return MilViewNationalityNationalityIceland, nil
	case "NATIONALITY_INDIA":
		return MilViewNationalityNationalityIndia, nil
	case "NATIONALITY_INDONESIA":
		return MilViewNationalityNationalityIndonesia, nil
	case "NATIONALITY_INTERNATIONAL_RED_CROSS":
		return MilViewNationalityNationalityInternationalRedCross, nil
	case "NATIONALITY_IRAQ":
		return MilViewNationalityNationalityIraq, nil
	case "NATIONALITY_IRELAND":
		return MilViewNationalityNationalityIreland, nil
	case "NATIONALITY_ISLAMIC_REPUBLIC_OF_IRAN":
		return MilViewNationalityNationalityIslamicRepublicOfIran, nil
	case "NATIONALITY_ISRAEL":
		return MilViewNationalityNationalityIsrael, nil
	case "NATIONALITY_ITALY":
		return MilViewNationalityNationalityItaly, nil
	case "NATIONALITY_JAMAICA":
		return MilViewNationalityNationalityJamaica, nil
	case "NATIONALITY_JAPAN":
		return MilViewNationalityNationalityJapan, nil
	case "NATIONALITY_JORDAN":
		return MilViewNationalityNationalityJordan, nil
	case "NATIONALITY_KAZAKHSTAN":
		return MilViewNationalityNationalityKazakhstan, nil
	case "NATIONALITY_KUWAIT":
		return MilViewNationalityNationalityKuwait, nil
	case "NATIONALITY_KYRGHYZ_REPUBLIC":
		return MilViewNationalityNationalityKyrghyzRepublic, nil
	case "NATIONALITY_LAO_PEOPLES_DEMOCRATIC_REPUBLIC":
		return MilViewNationalityNationalityLaoPeoplesDemocraticRepublic, nil
	case "NATIONALITY_LATVIA":
		return MilViewNationalityNationalityLatvia, nil
	case "NATIONALITY_LEBANON":
		return MilViewNationalityNationalityLebanon, nil
	case "NATIONALITY_LIBERIA":
		return MilViewNationalityNationalityLiberia, nil
	case "NATIONALITY_LITHUANIA":
		return MilViewNationalityNationalityLithuania, nil
	case "NATIONALITY_LUXEMBOURG":
		return MilViewNationalityNationalityLuxembourg, nil
	case "NATIONALITY_MADAGASCAR":
		return MilViewNationalityNationalityMadagascar, nil
	case "NATIONALITY_MALAYSIA":
		return MilViewNationalityNationalityMalaysia, nil
	case "NATIONALITY_MALTA":
		return MilViewNationalityNationalityMalta, nil
	case "NATIONALITY_MEXICO":
		return MilViewNationalityNationalityMexico, nil
	case "NATIONALITY_MOLDOVA":
		return MilViewNationalityNationalityMoldova, nil
	case "NATIONALITY_MONTENEGRO":
		return MilViewNationalityNationalityMontenegro, nil
	case "NATIONALITY_MOROCCO":
		return MilViewNationalityNationalityMorocco, nil
	case "NATIONALITY_MYANMAR":
		return MilViewNationalityNationalityMyanmar, nil
	case "NATIONALITY_NATO":
		return MilViewNationalityNationalityNato, nil
	case "NATIONALITY_NETHERLANDS":
		return MilViewNationalityNationalityNetherlands, nil
	case "NATIONALITY_NEW_ZEALAND":
		return MilViewNationalityNationalityNewZealand, nil
	case "NATIONALITY_NICARAGUA":
		return MilViewNationalityNationalityNicaragua, nil
	case "NATIONALITY_NIGERIA":
		return MilViewNationalityNationalityNigeria, nil
	case "NATIONALITY_NORWAY":
		return MilViewNationalityNationalityNorway, nil
	case "NATIONALITY_PAKISTAN":
		return MilViewNationalityNationalityPakistan, nil
	case "NATIONALITY_PANAMA":
		return MilViewNationalityNationalityPanama, nil
	case "NATIONALITY_PARAGUAY":
		return MilViewNationalityNationalityParaguay, nil
	case "NATIONALITY_PERU":
		return MilViewNationalityNationalityPeru, nil
	case "NATIONALITY_PHILIPPINES":
		return MilViewNationalityNationalityPhilippines, nil
	case "NATIONALITY_POLAND":
		return MilViewNationalityNationalityPoland, nil
	case "NATIONALITY_PORTUGAL":
		return MilViewNationalityNationalityPortugal, nil
	case "NATIONALITY_REPUBLIC_OF_KOREA":
		return MilViewNationalityNationalityRepublicOfKorea, nil
	case "NATIONALITY_ROMANIA":
		return MilViewNationalityNationalityRomania, nil
	case "NATIONALITY_RUSSIA":
		return MilViewNationalityNationalityRussia, nil
	case "NATIONALITY_SAUDI_ARABIA":
		return MilViewNationalityNationalitySaudiArabia, nil
	case "NATIONALITY_SENEGAL":
		return MilViewNationalityNationalitySenegal, nil
	case "NATIONALITY_SERBIA":
		return MilViewNationalityNationalitySerbia, nil
	case "NATIONALITY_SINGAPORE":
		return MilViewNationalityNationalitySingapore, nil
	case "NATIONALITY_SLOVAKIA":
		return MilViewNationalityNationalitySlovakia, nil
	case "NATIONALITY_SLOVENIA":
		return MilViewNationalityNationalitySlovenia, nil
	case "NATIONALITY_SOUTH_AFRICA":
		return MilViewNationalityNationalitySouthAfrica, nil
	case "NATIONALITY_SPAIN":
		return MilViewNationalityNationalitySpain, nil
	case "NATIONALITY_SUDAN":
		return MilViewNationalityNationalitySudan, nil
	case "NATIONALITY_SWEDEN":
		return MilViewNationalityNationalitySweden, nil
	case "NATIONALITY_SWITZERLAND":
		return MilViewNationalityNationalitySwitzerland, nil
	case "NATIONALITY_SYRIAN_ARAB_REPUBLIC":
		return MilViewNationalityNationalitySyrianArabRepublic, nil
	case "NATIONALITY_TAIWAN":
		return MilViewNationalityNationalityTaiwan, nil
	case "NATIONALITY_TAJIKISTAN":
		return MilViewNationalityNationalityTajikistan, nil
	case "NATIONALITY_THAILAND":
		return MilViewNationalityNationalityThailand, nil
	case "NATIONALITY_THE_FORMER_YUGOSLAV_REPUBLIC_OF_MACEDONIA":
		return MilViewNationalityNationalityTheFormerYugoslavRepublicOfMacedonia, nil
	case "NATIONALITY_TUNISIA":
		return MilViewNationalityNationalityTunisia, nil
	case "NATIONALITY_TURKEY":
		return MilViewNationalityNationalityTurkey, nil
	case "NATIONALITY_TURKMENISTAN":
		return MilViewNationalityNationalityTurkmenistan, nil
	case "NATIONALITY_UGANDA":
		return MilViewNationalityNationalityUganda, nil
	case "NATIONALITY_UKRAINE":
		return MilViewNationalityNationalityUkraine, nil
	case "NATIONALITY_UNITED_KINGDOM":
		return MilViewNationalityNationalityUnitedKingdom, nil
	case "NATIONALITY_UNITED_NATIONS":
		return MilViewNationalityNationalityUnitedNations, nil
	case "NATIONALITY_UNITED_REPUBLIC_OF_TANZANIA":
		return MilViewNationalityNationalityUnitedRepublicOfTanzania, nil
	case "NATIONALITY_UNITED_STATES_OF_AMERICA":
		return MilViewNationalityNationalityUnitedStatesOfAmerica, nil
	case "NATIONALITY_URUGUAY":
		return MilViewNationalityNationalityUruguay, nil
	case "NATIONALITY_UZBEKISTAN":
		return MilViewNationalityNationalityUzbekistan, nil
	case "NATIONALITY_VENEZUELA":
		return MilViewNationalityNationalityVenezuela, nil
	case "NATIONALITY_VIETNAM":
		return MilViewNationalityNationalityVietnam, nil
	case "NATIONALITY_YEMEN":
		return MilViewNationalityNationalityYemen, nil
	case "NATIONALITY_ZIMBABWE":
		return MilViewNationalityNationalityZimbabwe, nil
	}
	var t MilViewNationality
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (m MilViewNationality) Ptr() *MilViewNationality {
	return &m
}

var (
	mode5FieldMode5InterrogationResponse = big.NewInt(1 << 0)
	mode5FieldMode5                      = big.NewInt(1 << 1)
	mode5FieldMode5PlatformID            = big.NewInt(1 << 2)
	mode5FieldMode5Nationality           = big.NewInt(1 << 3)
)

// Describes the Mode 5 transponder interrogation status and codes.
type Mode5 struct {
	// The validity of the response from the Mode 5 interrogation.
	Mode5InterrogationResponse *Mode5Mode5InterrogationResponse `json:"mode5InterrogationResponse,omitempty" url:"mode5InterrogationResponse,omitempty"`
	// The Mode 5 code assigned to military assets.
	Mode5 *int `json:"mode5,omitempty" url:"mode5,omitempty"`
	// The Mode 5 platform identification code.
	Mode5PlatformID *int `json:"mode5PlatformId,omitempty" url:"mode5PlatformId,omitempty"`
	// The nationality or alliance included in the Mode 5 interrogation response. This value combined with the Mode 5
	//
	//	Platform ID provides a unique ID for assets from the respective nation. Used in conjunction with the Mode 5
	//	platform ID it provides IFF/SIF capabilities.
	Mode5Nationality *Mode5Mode5Nationality `json:"mode5Nationality,omitempty" url:"mode5Nationality,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (m *Mode5) GetMode5InterrogationResponse() *Mode5Mode5InterrogationResponse {
	if m == nil {
		return nil
	}
	return m.Mode5InterrogationResponse
}

func (m *Mode5) GetMode5() *int {
	if m == nil {
		return nil
	}
	return m.Mode5
}

func (m *Mode5) GetMode5PlatformID() *int {
	if m == nil {
		return nil
	}
	return m.Mode5PlatformID
}

func (m *Mode5) GetMode5Nationality() *Mode5Mode5Nationality {
	if m == nil {
		return nil
	}
	return m.Mode5Nationality
}

func (m *Mode5) GetExtraProperties() map[string]interface{} {
	if m == nil {
		return nil
	}
	return m.extraProperties
}

func (m *Mode5) require(field *big.Int) {
	next := new(big.Int)
	if m.explicitFields != nil {
		next.Set(m.explicitFields)
	}
	next.Or(next, field)
	m.explicitFields = next
}

// SetMode5InterrogationResponse sets the Mode5InterrogationResponse field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *Mode5) SetMode5InterrogationResponse(mode5InterrogationResponse *Mode5Mode5InterrogationResponse) {
	m.Mode5InterrogationResponse = mode5InterrogationResponse
	m.require(mode5FieldMode5InterrogationResponse)
}

// SetMode5 sets the Mode5 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *Mode5) SetMode5(mode5 *int) {
	m.Mode5 = mode5
	m.require(mode5FieldMode5)
}

// SetMode5PlatformID sets the Mode5PlatformID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *Mode5) SetMode5PlatformID(mode5PlatformID *int) {
	m.Mode5PlatformID = mode5PlatformID
	m.require(mode5FieldMode5PlatformID)
}

// SetMode5Nationality sets the Mode5Nationality field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *Mode5) SetMode5Nationality(mode5Nationality *Mode5Mode5Nationality) {
	m.Mode5Nationality = mode5Nationality
	m.require(mode5FieldMode5Nationality)
}

func (m *Mode5) UnmarshalJSON(data []byte) error {
	type unmarshaler Mode5
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*m = Mode5(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *m)
	if err != nil {
		return err
	}
	m.extraProperties = extraProperties
	m.rawJSON = json.RawMessage(data)
	return nil
}

func (m *Mode5) MarshalJSON() ([]byte, error) {
	type embed Mode5
	var marshaler = struct {
		embed
	}{
		embed: embed(*m),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, m.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (m *Mode5) String() string {
	if m == nil {
		return "<nil>"
	}
	if len(m.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(m.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(m); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", m)
}

// The validity of the response from the Mode 5 interrogation.
type Mode5Mode5InterrogationResponse string

const (
	Mode5Mode5InterrogationResponseInterrogationResponseInvalid    Mode5Mode5InterrogationResponse = "INTERROGATION_RESPONSE_INVALID"
	Mode5Mode5InterrogationResponseInterrogationResponseCorrect    Mode5Mode5InterrogationResponse = "INTERROGATION_RESPONSE_CORRECT"
	Mode5Mode5InterrogationResponseInterrogationResponseIncorrect  Mode5Mode5InterrogationResponse = "INTERROGATION_RESPONSE_INCORRECT"
	Mode5Mode5InterrogationResponseInterrogationResponseNoResponse Mode5Mode5InterrogationResponse = "INTERROGATION_RESPONSE_NO_RESPONSE"
)

func NewMode5Mode5InterrogationResponseFromString(s string) (Mode5Mode5InterrogationResponse, error) {
	switch s {
	case "INTERROGATION_RESPONSE_INVALID":
		return Mode5Mode5InterrogationResponseInterrogationResponseInvalid, nil
	case "INTERROGATION_RESPONSE_CORRECT":
		return Mode5Mode5InterrogationResponseInterrogationResponseCorrect, nil
	case "INTERROGATION_RESPONSE_INCORRECT":
		return Mode5Mode5InterrogationResponseInterrogationResponseIncorrect, nil
	case "INTERROGATION_RESPONSE_NO_RESPONSE":
		return Mode5Mode5InterrogationResponseInterrogationResponseNoResponse, nil
	}
	var t Mode5Mode5InterrogationResponse
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (m Mode5Mode5InterrogationResponse) Ptr() *Mode5Mode5InterrogationResponse {
	return &m
}

// The nationality or alliance included in the Mode 5 interrogation response. This value combined with the Mode 5
//
//	Platform ID provides a unique ID for assets from the respective nation. Used in conjunction with the Mode 5
//	platform ID it provides IFF/SIF capabilities.
type Mode5Mode5Nationality string

const (
	Mode5Mode5NationalityNationalityInvalid                              Mode5Mode5Nationality = "NATIONALITY_INVALID"
	Mode5Mode5NationalityNationalityAlbania                              Mode5Mode5Nationality = "NATIONALITY_ALBANIA"
	Mode5Mode5NationalityNationalityAlgeria                              Mode5Mode5Nationality = "NATIONALITY_ALGERIA"
	Mode5Mode5NationalityNationalityArgentina                            Mode5Mode5Nationality = "NATIONALITY_ARGENTINA"
	Mode5Mode5NationalityNationalityArmenia                              Mode5Mode5Nationality = "NATIONALITY_ARMENIA"
	Mode5Mode5NationalityNationalityAustralia                            Mode5Mode5Nationality = "NATIONALITY_AUSTRALIA"
	Mode5Mode5NationalityNationalityAustria                              Mode5Mode5Nationality = "NATIONALITY_AUSTRIA"
	Mode5Mode5NationalityNationalityAzerbaijan                           Mode5Mode5Nationality = "NATIONALITY_AZERBAIJAN"
	Mode5Mode5NationalityNationalityBelarus                              Mode5Mode5Nationality = "NATIONALITY_BELARUS"
	Mode5Mode5NationalityNationalityBelgium                              Mode5Mode5Nationality = "NATIONALITY_BELGIUM"
	Mode5Mode5NationalityNationalityBolivia                              Mode5Mode5Nationality = "NATIONALITY_BOLIVIA"
	Mode5Mode5NationalityNationalityBosniaAndHerzegovina                 Mode5Mode5Nationality = "NATIONALITY_BOSNIA_AND_HERZEGOVINA"
	Mode5Mode5NationalityNationalityBrazil                               Mode5Mode5Nationality = "NATIONALITY_BRAZIL"
	Mode5Mode5NationalityNationalityBulgaria                             Mode5Mode5Nationality = "NATIONALITY_BULGARIA"
	Mode5Mode5NationalityNationalityCambodia                             Mode5Mode5Nationality = "NATIONALITY_CAMBODIA"
	Mode5Mode5NationalityNationalityCanada                               Mode5Mode5Nationality = "NATIONALITY_CANADA"
	Mode5Mode5NationalityNationalityChile                                Mode5Mode5Nationality = "NATIONALITY_CHILE"
	Mode5Mode5NationalityNationalityChina                                Mode5Mode5Nationality = "NATIONALITY_CHINA"
	Mode5Mode5NationalityNationalityColombia                             Mode5Mode5Nationality = "NATIONALITY_COLOMBIA"
	Mode5Mode5NationalityNationalityCroatia                              Mode5Mode5Nationality = "NATIONALITY_CROATIA"
	Mode5Mode5NationalityNationalityCuba                                 Mode5Mode5Nationality = "NATIONALITY_CUBA"
	Mode5Mode5NationalityNationalityCyprus                               Mode5Mode5Nationality = "NATIONALITY_CYPRUS"
	Mode5Mode5NationalityNationalityCzechRepublic                        Mode5Mode5Nationality = "NATIONALITY_CZECH_REPUBLIC"
	Mode5Mode5NationalityNationalityDemocraticPeoplesRepublicOfKorea     Mode5Mode5Nationality = "NATIONALITY_DEMOCRATIC_PEOPLES_REPUBLIC_OF_KOREA"
	Mode5Mode5NationalityNationalityDenmark                              Mode5Mode5Nationality = "NATIONALITY_DENMARK"
	Mode5Mode5NationalityNationalityDominicanRepublic                    Mode5Mode5Nationality = "NATIONALITY_DOMINICAN_REPUBLIC"
	Mode5Mode5NationalityNationalityEcuador                              Mode5Mode5Nationality = "NATIONALITY_ECUADOR"
	Mode5Mode5NationalityNationalityEgypt                                Mode5Mode5Nationality = "NATIONALITY_EGYPT"
	Mode5Mode5NationalityNationalityEstonia                              Mode5Mode5Nationality = "NATIONALITY_ESTONIA"
	Mode5Mode5NationalityNationalityEthiopia                             Mode5Mode5Nationality = "NATIONALITY_ETHIOPIA"
	Mode5Mode5NationalityNationalityFinland                              Mode5Mode5Nationality = "NATIONALITY_FINLAND"
	Mode5Mode5NationalityNationalityFrance                               Mode5Mode5Nationality = "NATIONALITY_FRANCE"
	Mode5Mode5NationalityNationalityGeorgia                              Mode5Mode5Nationality = "NATIONALITY_GEORGIA"
	Mode5Mode5NationalityNationalityGermany                              Mode5Mode5Nationality = "NATIONALITY_GERMANY"
	Mode5Mode5NationalityNationalityGreece                               Mode5Mode5Nationality = "NATIONALITY_GREECE"
	Mode5Mode5NationalityNationalityGuatemala                            Mode5Mode5Nationality = "NATIONALITY_GUATEMALA"
	Mode5Mode5NationalityNationalityGuinea                               Mode5Mode5Nationality = "NATIONALITY_GUINEA"
	Mode5Mode5NationalityNationalityHungary                              Mode5Mode5Nationality = "NATIONALITY_HUNGARY"
	Mode5Mode5NationalityNationalityIceland                              Mode5Mode5Nationality = "NATIONALITY_ICELAND"
	Mode5Mode5NationalityNationalityIndia                                Mode5Mode5Nationality = "NATIONALITY_INDIA"
	Mode5Mode5NationalityNationalityIndonesia                            Mode5Mode5Nationality = "NATIONALITY_INDONESIA"
	Mode5Mode5NationalityNationalityInternationalRedCross                Mode5Mode5Nationality = "NATIONALITY_INTERNATIONAL_RED_CROSS"
	Mode5Mode5NationalityNationalityIraq                                 Mode5Mode5Nationality = "NATIONALITY_IRAQ"
	Mode5Mode5NationalityNationalityIreland                              Mode5Mode5Nationality = "NATIONALITY_IRELAND"
	Mode5Mode5NationalityNationalityIslamicRepublicOfIran                Mode5Mode5Nationality = "NATIONALITY_ISLAMIC_REPUBLIC_OF_IRAN"
	Mode5Mode5NationalityNationalityIsrael                               Mode5Mode5Nationality = "NATIONALITY_ISRAEL"
	Mode5Mode5NationalityNationalityItaly                                Mode5Mode5Nationality = "NATIONALITY_ITALY"
	Mode5Mode5NationalityNationalityJamaica                              Mode5Mode5Nationality = "NATIONALITY_JAMAICA"
	Mode5Mode5NationalityNationalityJapan                                Mode5Mode5Nationality = "NATIONALITY_JAPAN"
	Mode5Mode5NationalityNationalityJordan                               Mode5Mode5Nationality = "NATIONALITY_JORDAN"
	Mode5Mode5NationalityNationalityKazakhstan                           Mode5Mode5Nationality = "NATIONALITY_KAZAKHSTAN"
	Mode5Mode5NationalityNationalityKuwait                               Mode5Mode5Nationality = "NATIONALITY_KUWAIT"
	Mode5Mode5NationalityNationalityKyrghyzRepublic                      Mode5Mode5Nationality = "NATIONALITY_KYRGHYZ_REPUBLIC"
	Mode5Mode5NationalityNationalityLaoPeoplesDemocraticRepublic         Mode5Mode5Nationality = "NATIONALITY_LAO_PEOPLES_DEMOCRATIC_REPUBLIC"
	Mode5Mode5NationalityNationalityLatvia                               Mode5Mode5Nationality = "NATIONALITY_LATVIA"
	Mode5Mode5NationalityNationalityLebanon                              Mode5Mode5Nationality = "NATIONALITY_LEBANON"
	Mode5Mode5NationalityNationalityLiberia                              Mode5Mode5Nationality = "NATIONALITY_LIBERIA"
	Mode5Mode5NationalityNationalityLithuania                            Mode5Mode5Nationality = "NATIONALITY_LITHUANIA"
	Mode5Mode5NationalityNationalityLuxembourg                           Mode5Mode5Nationality = "NATIONALITY_LUXEMBOURG"
	Mode5Mode5NationalityNationalityMadagascar                           Mode5Mode5Nationality = "NATIONALITY_MADAGASCAR"
	Mode5Mode5NationalityNationalityMalaysia                             Mode5Mode5Nationality = "NATIONALITY_MALAYSIA"
	Mode5Mode5NationalityNationalityMalta                                Mode5Mode5Nationality = "NATIONALITY_MALTA"
	Mode5Mode5NationalityNationalityMexico                               Mode5Mode5Nationality = "NATIONALITY_MEXICO"
	Mode5Mode5NationalityNationalityMoldova                              Mode5Mode5Nationality = "NATIONALITY_MOLDOVA"
	Mode5Mode5NationalityNationalityMontenegro                           Mode5Mode5Nationality = "NATIONALITY_MONTENEGRO"
	Mode5Mode5NationalityNationalityMorocco                              Mode5Mode5Nationality = "NATIONALITY_MOROCCO"
	Mode5Mode5NationalityNationalityMyanmar                              Mode5Mode5Nationality = "NATIONALITY_MYANMAR"
	Mode5Mode5NationalityNationalityNato                                 Mode5Mode5Nationality = "NATIONALITY_NATO"
	Mode5Mode5NationalityNationalityNetherlands                          Mode5Mode5Nationality = "NATIONALITY_NETHERLANDS"
	Mode5Mode5NationalityNationalityNewZealand                           Mode5Mode5Nationality = "NATIONALITY_NEW_ZEALAND"
	Mode5Mode5NationalityNationalityNicaragua                            Mode5Mode5Nationality = "NATIONALITY_NICARAGUA"
	Mode5Mode5NationalityNationalityNigeria                              Mode5Mode5Nationality = "NATIONALITY_NIGERIA"
	Mode5Mode5NationalityNationalityNorway                               Mode5Mode5Nationality = "NATIONALITY_NORWAY"
	Mode5Mode5NationalityNationalityPakistan                             Mode5Mode5Nationality = "NATIONALITY_PAKISTAN"
	Mode5Mode5NationalityNationalityPanama                               Mode5Mode5Nationality = "NATIONALITY_PANAMA"
	Mode5Mode5NationalityNationalityParaguay                             Mode5Mode5Nationality = "NATIONALITY_PARAGUAY"
	Mode5Mode5NationalityNationalityPeru                                 Mode5Mode5Nationality = "NATIONALITY_PERU"
	Mode5Mode5NationalityNationalityPhilippines                          Mode5Mode5Nationality = "NATIONALITY_PHILIPPINES"
	Mode5Mode5NationalityNationalityPoland                               Mode5Mode5Nationality = "NATIONALITY_POLAND"
	Mode5Mode5NationalityNationalityPortugal                             Mode5Mode5Nationality = "NATIONALITY_PORTUGAL"
	Mode5Mode5NationalityNationalityRepublicOfKorea                      Mode5Mode5Nationality = "NATIONALITY_REPUBLIC_OF_KOREA"
	Mode5Mode5NationalityNationalityRomania                              Mode5Mode5Nationality = "NATIONALITY_ROMANIA"
	Mode5Mode5NationalityNationalityRussia                               Mode5Mode5Nationality = "NATIONALITY_RUSSIA"
	Mode5Mode5NationalityNationalitySaudiArabia                          Mode5Mode5Nationality = "NATIONALITY_SAUDI_ARABIA"
	Mode5Mode5NationalityNationalitySenegal                              Mode5Mode5Nationality = "NATIONALITY_SENEGAL"
	Mode5Mode5NationalityNationalitySerbia                               Mode5Mode5Nationality = "NATIONALITY_SERBIA"
	Mode5Mode5NationalityNationalitySingapore                            Mode5Mode5Nationality = "NATIONALITY_SINGAPORE"
	Mode5Mode5NationalityNationalitySlovakia                             Mode5Mode5Nationality = "NATIONALITY_SLOVAKIA"
	Mode5Mode5NationalityNationalitySlovenia                             Mode5Mode5Nationality = "NATIONALITY_SLOVENIA"
	Mode5Mode5NationalityNationalitySouthAfrica                          Mode5Mode5Nationality = "NATIONALITY_SOUTH_AFRICA"
	Mode5Mode5NationalityNationalitySpain                                Mode5Mode5Nationality = "NATIONALITY_SPAIN"
	Mode5Mode5NationalityNationalitySudan                                Mode5Mode5Nationality = "NATIONALITY_SUDAN"
	Mode5Mode5NationalityNationalitySweden                               Mode5Mode5Nationality = "NATIONALITY_SWEDEN"
	Mode5Mode5NationalityNationalitySwitzerland                          Mode5Mode5Nationality = "NATIONALITY_SWITZERLAND"
	Mode5Mode5NationalityNationalitySyrianArabRepublic                   Mode5Mode5Nationality = "NATIONALITY_SYRIAN_ARAB_REPUBLIC"
	Mode5Mode5NationalityNationalityTaiwan                               Mode5Mode5Nationality = "NATIONALITY_TAIWAN"
	Mode5Mode5NationalityNationalityTajikistan                           Mode5Mode5Nationality = "NATIONALITY_TAJIKISTAN"
	Mode5Mode5NationalityNationalityThailand                             Mode5Mode5Nationality = "NATIONALITY_THAILAND"
	Mode5Mode5NationalityNationalityTheFormerYugoslavRepublicOfMacedonia Mode5Mode5Nationality = "NATIONALITY_THE_FORMER_YUGOSLAV_REPUBLIC_OF_MACEDONIA"
	Mode5Mode5NationalityNationalityTunisia                              Mode5Mode5Nationality = "NATIONALITY_TUNISIA"
	Mode5Mode5NationalityNationalityTurkey                               Mode5Mode5Nationality = "NATIONALITY_TURKEY"
	Mode5Mode5NationalityNationalityTurkmenistan                         Mode5Mode5Nationality = "NATIONALITY_TURKMENISTAN"
	Mode5Mode5NationalityNationalityUganda                               Mode5Mode5Nationality = "NATIONALITY_UGANDA"
	Mode5Mode5NationalityNationalityUkraine                              Mode5Mode5Nationality = "NATIONALITY_UKRAINE"
	Mode5Mode5NationalityNationalityUnitedKingdom                        Mode5Mode5Nationality = "NATIONALITY_UNITED_KINGDOM"
	Mode5Mode5NationalityNationalityUnitedNations                        Mode5Mode5Nationality = "NATIONALITY_UNITED_NATIONS"
	Mode5Mode5NationalityNationalityUnitedRepublicOfTanzania             Mode5Mode5Nationality = "NATIONALITY_UNITED_REPUBLIC_OF_TANZANIA"
	Mode5Mode5NationalityNationalityUnitedStatesOfAmerica                Mode5Mode5Nationality = "NATIONALITY_UNITED_STATES_OF_AMERICA"
	Mode5Mode5NationalityNationalityUruguay                              Mode5Mode5Nationality = "NATIONALITY_URUGUAY"
	Mode5Mode5NationalityNationalityUzbekistan                           Mode5Mode5Nationality = "NATIONALITY_UZBEKISTAN"
	Mode5Mode5NationalityNationalityVenezuela                            Mode5Mode5Nationality = "NATIONALITY_VENEZUELA"
	Mode5Mode5NationalityNationalityVietnam                              Mode5Mode5Nationality = "NATIONALITY_VIETNAM"
	Mode5Mode5NationalityNationalityYemen                                Mode5Mode5Nationality = "NATIONALITY_YEMEN"
	Mode5Mode5NationalityNationalityZimbabwe                             Mode5Mode5Nationality = "NATIONALITY_ZIMBABWE"
)

func NewMode5Mode5NationalityFromString(s string) (Mode5Mode5Nationality, error) {
	switch s {
	case "NATIONALITY_INVALID":
		return Mode5Mode5NationalityNationalityInvalid, nil
	case "NATIONALITY_ALBANIA":
		return Mode5Mode5NationalityNationalityAlbania, nil
	case "NATIONALITY_ALGERIA":
		return Mode5Mode5NationalityNationalityAlgeria, nil
	case "NATIONALITY_ARGENTINA":
		return Mode5Mode5NationalityNationalityArgentina, nil
	case "NATIONALITY_ARMENIA":
		return Mode5Mode5NationalityNationalityArmenia, nil
	case "NATIONALITY_AUSTRALIA":
		return Mode5Mode5NationalityNationalityAustralia, nil
	case "NATIONALITY_AUSTRIA":
		return Mode5Mode5NationalityNationalityAustria, nil
	case "NATIONALITY_AZERBAIJAN":
		return Mode5Mode5NationalityNationalityAzerbaijan, nil
	case "NATIONALITY_BELARUS":
		return Mode5Mode5NationalityNationalityBelarus, nil
	case "NATIONALITY_BELGIUM":
		return Mode5Mode5NationalityNationalityBelgium, nil
	case "NATIONALITY_BOLIVIA":
		return Mode5Mode5NationalityNationalityBolivia, nil
	case "NATIONALITY_BOSNIA_AND_HERZEGOVINA":
		return Mode5Mode5NationalityNationalityBosniaAndHerzegovina, nil
	case "NATIONALITY_BRAZIL":
		return Mode5Mode5NationalityNationalityBrazil, nil
	case "NATIONALITY_BULGARIA":
		return Mode5Mode5NationalityNationalityBulgaria, nil
	case "NATIONALITY_CAMBODIA":
		return Mode5Mode5NationalityNationalityCambodia, nil
	case "NATIONALITY_CANADA":
		return Mode5Mode5NationalityNationalityCanada, nil
	case "NATIONALITY_CHILE":
		return Mode5Mode5NationalityNationalityChile, nil
	case "NATIONALITY_CHINA":
		return Mode5Mode5NationalityNationalityChina, nil
	case "NATIONALITY_COLOMBIA":
		return Mode5Mode5NationalityNationalityColombia, nil
	case "NATIONALITY_CROATIA":
		return Mode5Mode5NationalityNationalityCroatia, nil
	case "NATIONALITY_CUBA":
		return Mode5Mode5NationalityNationalityCuba, nil
	case "NATIONALITY_CYPRUS":
		return Mode5Mode5NationalityNationalityCyprus, nil
	case "NATIONALITY_CZECH_REPUBLIC":
		return Mode5Mode5NationalityNationalityCzechRepublic, nil
	case "NATIONALITY_DEMOCRATIC_PEOPLES_REPUBLIC_OF_KOREA":
		return Mode5Mode5NationalityNationalityDemocraticPeoplesRepublicOfKorea, nil
	case "NATIONALITY_DENMARK":
		return Mode5Mode5NationalityNationalityDenmark, nil
	case "NATIONALITY_DOMINICAN_REPUBLIC":
		return Mode5Mode5NationalityNationalityDominicanRepublic, nil
	case "NATIONALITY_ECUADOR":
		return Mode5Mode5NationalityNationalityEcuador, nil
	case "NATIONALITY_EGYPT":
		return Mode5Mode5NationalityNationalityEgypt, nil
	case "NATIONALITY_ESTONIA":
		return Mode5Mode5NationalityNationalityEstonia, nil
	case "NATIONALITY_ETHIOPIA":
		return Mode5Mode5NationalityNationalityEthiopia, nil
	case "NATIONALITY_FINLAND":
		return Mode5Mode5NationalityNationalityFinland, nil
	case "NATIONALITY_FRANCE":
		return Mode5Mode5NationalityNationalityFrance, nil
	case "NATIONALITY_GEORGIA":
		return Mode5Mode5NationalityNationalityGeorgia, nil
	case "NATIONALITY_GERMANY":
		return Mode5Mode5NationalityNationalityGermany, nil
	case "NATIONALITY_GREECE":
		return Mode5Mode5NationalityNationalityGreece, nil
	case "NATIONALITY_GUATEMALA":
		return Mode5Mode5NationalityNationalityGuatemala, nil
	case "NATIONALITY_GUINEA":
		return Mode5Mode5NationalityNationalityGuinea, nil
	case "NATIONALITY_HUNGARY":
		return Mode5Mode5NationalityNationalityHungary, nil
	case "NATIONALITY_ICELAND":
		return Mode5Mode5NationalityNationalityIceland, nil
	case "NATIONALITY_INDIA":
		return Mode5Mode5NationalityNationalityIndia, nil
	case "NATIONALITY_INDONESIA":
		return Mode5Mode5NationalityNationalityIndonesia, nil
	case "NATIONALITY_INTERNATIONAL_RED_CROSS":
		return Mode5Mode5NationalityNationalityInternationalRedCross, nil
	case "NATIONALITY_IRAQ":
		return Mode5Mode5NationalityNationalityIraq, nil
	case "NATIONALITY_IRELAND":
		return Mode5Mode5NationalityNationalityIreland, nil
	case "NATIONALITY_ISLAMIC_REPUBLIC_OF_IRAN":
		return Mode5Mode5NationalityNationalityIslamicRepublicOfIran, nil
	case "NATIONALITY_ISRAEL":
		return Mode5Mode5NationalityNationalityIsrael, nil
	case "NATIONALITY_ITALY":
		return Mode5Mode5NationalityNationalityItaly, nil
	case "NATIONALITY_JAMAICA":
		return Mode5Mode5NationalityNationalityJamaica, nil
	case "NATIONALITY_JAPAN":
		return Mode5Mode5NationalityNationalityJapan, nil
	case "NATIONALITY_JORDAN":
		return Mode5Mode5NationalityNationalityJordan, nil
	case "NATIONALITY_KAZAKHSTAN":
		return Mode5Mode5NationalityNationalityKazakhstan, nil
	case "NATIONALITY_KUWAIT":
		return Mode5Mode5NationalityNationalityKuwait, nil
	case "NATIONALITY_KYRGHYZ_REPUBLIC":
		return Mode5Mode5NationalityNationalityKyrghyzRepublic, nil
	case "NATIONALITY_LAO_PEOPLES_DEMOCRATIC_REPUBLIC":
		return Mode5Mode5NationalityNationalityLaoPeoplesDemocraticRepublic, nil
	case "NATIONALITY_LATVIA":
		return Mode5Mode5NationalityNationalityLatvia, nil
	case "NATIONALITY_LEBANON":
		return Mode5Mode5NationalityNationalityLebanon, nil
	case "NATIONALITY_LIBERIA":
		return Mode5Mode5NationalityNationalityLiberia, nil
	case "NATIONALITY_LITHUANIA":
		return Mode5Mode5NationalityNationalityLithuania, nil
	case "NATIONALITY_LUXEMBOURG":
		return Mode5Mode5NationalityNationalityLuxembourg, nil
	case "NATIONALITY_MADAGASCAR":
		return Mode5Mode5NationalityNationalityMadagascar, nil
	case "NATIONALITY_MALAYSIA":
		return Mode5Mode5NationalityNationalityMalaysia, nil
	case "NATIONALITY_MALTA":
		return Mode5Mode5NationalityNationalityMalta, nil
	case "NATIONALITY_MEXICO":
		return Mode5Mode5NationalityNationalityMexico, nil
	case "NATIONALITY_MOLDOVA":
		return Mode5Mode5NationalityNationalityMoldova, nil
	case "NATIONALITY_MONTENEGRO":
		return Mode5Mode5NationalityNationalityMontenegro, nil
	case "NATIONALITY_MOROCCO":
		return Mode5Mode5NationalityNationalityMorocco, nil
	case "NATIONALITY_MYANMAR":
		return Mode5Mode5NationalityNationalityMyanmar, nil
	case "NATIONALITY_NATO":
		return Mode5Mode5NationalityNationalityNato, nil
	case "NATIONALITY_NETHERLANDS":
		return Mode5Mode5NationalityNationalityNetherlands, nil
	case "NATIONALITY_NEW_ZEALAND":
		return Mode5Mode5NationalityNationalityNewZealand, nil
	case "NATIONALITY_NICARAGUA":
		return Mode5Mode5NationalityNationalityNicaragua, nil
	case "NATIONALITY_NIGERIA":
		return Mode5Mode5NationalityNationalityNigeria, nil
	case "NATIONALITY_NORWAY":
		return Mode5Mode5NationalityNationalityNorway, nil
	case "NATIONALITY_PAKISTAN":
		return Mode5Mode5NationalityNationalityPakistan, nil
	case "NATIONALITY_PANAMA":
		return Mode5Mode5NationalityNationalityPanama, nil
	case "NATIONALITY_PARAGUAY":
		return Mode5Mode5NationalityNationalityParaguay, nil
	case "NATIONALITY_PERU":
		return Mode5Mode5NationalityNationalityPeru, nil
	case "NATIONALITY_PHILIPPINES":
		return Mode5Mode5NationalityNationalityPhilippines, nil
	case "NATIONALITY_POLAND":
		return Mode5Mode5NationalityNationalityPoland, nil
	case "NATIONALITY_PORTUGAL":
		return Mode5Mode5NationalityNationalityPortugal, nil
	case "NATIONALITY_REPUBLIC_OF_KOREA":
		return Mode5Mode5NationalityNationalityRepublicOfKorea, nil
	case "NATIONALITY_ROMANIA":
		return Mode5Mode5NationalityNationalityRomania, nil
	case "NATIONALITY_RUSSIA":
		return Mode5Mode5NationalityNationalityRussia, nil
	case "NATIONALITY_SAUDI_ARABIA":
		return Mode5Mode5NationalityNationalitySaudiArabia, nil
	case "NATIONALITY_SENEGAL":
		return Mode5Mode5NationalityNationalitySenegal, nil
	case "NATIONALITY_SERBIA":
		return Mode5Mode5NationalityNationalitySerbia, nil
	case "NATIONALITY_SINGAPORE":
		return Mode5Mode5NationalityNationalitySingapore, nil
	case "NATIONALITY_SLOVAKIA":
		return Mode5Mode5NationalityNationalitySlovakia, nil
	case "NATIONALITY_SLOVENIA":
		return Mode5Mode5NationalityNationalitySlovenia, nil
	case "NATIONALITY_SOUTH_AFRICA":
		return Mode5Mode5NationalityNationalitySouthAfrica, nil
	case "NATIONALITY_SPAIN":
		return Mode5Mode5NationalityNationalitySpain, nil
	case "NATIONALITY_SUDAN":
		return Mode5Mode5NationalityNationalitySudan, nil
	case "NATIONALITY_SWEDEN":
		return Mode5Mode5NationalityNationalitySweden, nil
	case "NATIONALITY_SWITZERLAND":
		return Mode5Mode5NationalityNationalitySwitzerland, nil
	case "NATIONALITY_SYRIAN_ARAB_REPUBLIC":
		return Mode5Mode5NationalityNationalitySyrianArabRepublic, nil
	case "NATIONALITY_TAIWAN":
		return Mode5Mode5NationalityNationalityTaiwan, nil
	case "NATIONALITY_TAJIKISTAN":
		return Mode5Mode5NationalityNationalityTajikistan, nil
	case "NATIONALITY_THAILAND":
		return Mode5Mode5NationalityNationalityThailand, nil
	case "NATIONALITY_THE_FORMER_YUGOSLAV_REPUBLIC_OF_MACEDONIA":
		return Mode5Mode5NationalityNationalityTheFormerYugoslavRepublicOfMacedonia, nil
	case "NATIONALITY_TUNISIA":
		return Mode5Mode5NationalityNationalityTunisia, nil
	case "NATIONALITY_TURKEY":
		return Mode5Mode5NationalityNationalityTurkey, nil
	case "NATIONALITY_TURKMENISTAN":
		return Mode5Mode5NationalityNationalityTurkmenistan, nil
	case "NATIONALITY_UGANDA":
		return Mode5Mode5NationalityNationalityUganda, nil
	case "NATIONALITY_UKRAINE":
		return Mode5Mode5NationalityNationalityUkraine, nil
	case "NATIONALITY_UNITED_KINGDOM":
		return Mode5Mode5NationalityNationalityUnitedKingdom, nil
	case "NATIONALITY_UNITED_NATIONS":
		return Mode5Mode5NationalityNationalityUnitedNations, nil
	case "NATIONALITY_UNITED_REPUBLIC_OF_TANZANIA":
		return Mode5Mode5NationalityNationalityUnitedRepublicOfTanzania, nil
	case "NATIONALITY_UNITED_STATES_OF_AMERICA":
		return Mode5Mode5NationalityNationalityUnitedStatesOfAmerica, nil
	case "NATIONALITY_URUGUAY":
		return Mode5Mode5NationalityNationalityUruguay, nil
	case "NATIONALITY_UZBEKISTAN":
		return Mode5Mode5NationalityNationalityUzbekistan, nil
	case "NATIONALITY_VENEZUELA":
		return Mode5Mode5NationalityNationalityVenezuela, nil
	case "NATIONALITY_VIETNAM":
		return Mode5Mode5NationalityNationalityVietnam, nil
	case "NATIONALITY_YEMEN":
		return Mode5Mode5NationalityNationalityYemen, nil
	case "NATIONALITY_ZIMBABWE":
		return Mode5Mode5NationalityNationalityZimbabwe, nil
	}
	var t Mode5Mode5Nationality
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (m Mode5Mode5Nationality) Ptr() *Mode5Mode5Nationality {
	return &m
}

var (
	modeSFieldID      = big.NewInt(1 << 0)
	modeSFieldAddress = big.NewInt(1 << 1)
)

// Describes the Mode S codes.
type ModeS struct {
	// Mode S identifier which comprises of 8 alphanumeric characters.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The Mode S ICAO aircraft address. Expected values are between 1 and 16777214 decimal. The Mode S address is
	//
	//	considered unique.
	Address *int `json:"address,omitempty" url:"address,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (m *ModeS) GetID() *string {
	if m == nil {
		return nil
	}
	return m.ID
}

func (m *ModeS) GetAddress() *int {
	if m == nil {
		return nil
	}
	return m.Address
}

func (m *ModeS) GetExtraProperties() map[string]interface{} {
	if m == nil {
		return nil
	}
	return m.extraProperties
}

func (m *ModeS) require(field *big.Int) {
	next := new(big.Int)
	if m.explicitFields != nil {
		next.Set(m.explicitFields)
	}
	next.Or(next, field)
	m.explicitFields = next
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *ModeS) SetID(id *string) {
	m.ID = id
	m.require(modeSFieldID)
}

// SetAddress sets the Address field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *ModeS) SetAddress(address *int) {
	m.Address = address
	m.require(modeSFieldAddress)
}

func (m *ModeS) UnmarshalJSON(data []byte) error {
	type unmarshaler ModeS
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*m = ModeS(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *m)
	if err != nil {
		return err
	}
	m.extraProperties = extraProperties
	m.rawJSON = json.RawMessage(data)
	return nil
}

func (m *ModeS) MarshalJSON() ([]byte, error) {
	type embed ModeS
	var marshaler = struct {
		embed
	}{
		embed: embed(*m),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, m.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (m *ModeS) String() string {
	if m == nil {
		return "<nil>"
	}
	if len(m.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(m.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(m); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", m)
}

var (
	munitionFieldMunitionID    = big.NewInt(1 << 0)
	munitionFieldName          = big.NewInt(1 << 1)
	munitionFieldQuantityUnits = big.NewInt(1 << 2)
)

// Munition describes an entity's munitions stores
type Munition struct {
	// Unique munition identifier
	MunitionID *string `json:"munitionId,omitempty" url:"munitionId,omitempty"`
	// Long form name of the munition
	Name *string `json:"name,omitempty" url:"name,omitempty"`
	// Number of units
	QuantityUnits *int `json:"quantityUnits,omitempty" url:"quantityUnits,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (m *Munition) GetMunitionID() *string {
	if m == nil {
		return nil
	}
	return m.MunitionID
}

func (m *Munition) GetName() *string {
	if m == nil {
		return nil
	}
	return m.Name
}

func (m *Munition) GetQuantityUnits() *int {
	if m == nil {
		return nil
	}
	return m.QuantityUnits
}

func (m *Munition) GetExtraProperties() map[string]interface{} {
	if m == nil {
		return nil
	}
	return m.extraProperties
}

func (m *Munition) require(field *big.Int) {
	next := new(big.Int)
	if m.explicitFields != nil {
		next.Set(m.explicitFields)
	}
	next.Or(next, field)
	m.explicitFields = next
}

// SetMunitionID sets the MunitionID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *Munition) SetMunitionID(munitionID *string) {
	m.MunitionID = munitionID
	m.require(munitionFieldMunitionID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *Munition) SetName(name *string) {
	m.Name = name
	m.require(munitionFieldName)
}

// SetQuantityUnits sets the QuantityUnits field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (m *Munition) SetQuantityUnits(quantityUnits *int) {
	m.QuantityUnits = quantityUnits
	m.require(munitionFieldQuantityUnits)
}

func (m *Munition) UnmarshalJSON(data []byte) error {
	type unmarshaler Munition
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*m = Munition(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *m)
	if err != nil {
		return err
	}
	m.extraProperties = extraProperties
	m.rawJSON = json.RawMessage(data)
	return nil
}

func (m *Munition) MarshalJSON() ([]byte, error) {
	type embed Munition
	var marshaler = struct {
		embed
	}{
		embed: embed(*m),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, m.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (m *Munition) String() string {
	if m == nil {
		return "<nil>"
	}
	if len(m.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(m.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(m); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", m)
}

type NonPrimaryMembership struct {

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (n *NonPrimaryMembership) GetExtraProperties() map[string]interface{} {
	if n == nil {
		return nil
	}
	return n.extraProperties
}

func (n *NonPrimaryMembership) require(field *big.Int) {
	next := new(big.Int)
	if n.explicitFields != nil {
		next.Set(n.explicitFields)
	}
	next.Or(next, field)
	n.explicitFields = next
}

func (n *NonPrimaryMembership) UnmarshalJSON(data []byte) error {
	type unmarshaler NonPrimaryMembership
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*n = NonPrimaryMembership(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *n)
	if err != nil {
		return err
	}
	n.extraProperties = extraProperties
	n.rawJSON = json.RawMessage(data)
	return nil
}

func (n *NonPrimaryMembership) MarshalJSON() ([]byte, error) {
	type embed NonPrimaryMembership
	var marshaler = struct {
		embed
	}{
		embed: embed(*n),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, n.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (n *NonPrimaryMembership) String() string {
	if n == nil {
		return "<nil>"
	}
	if len(n.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(n.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(n); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", n)
}

var (
	ontologyFieldPlatformType = big.NewInt(1 << 0)
	ontologyFieldSpecificType = big.NewInt(1 << 1)
	ontologyFieldTemplate     = big.NewInt(1 << 2)
)

// Ontology of the entity.
type Ontology struct {
	// A string that describes the entity's high-level type with natural language.
	PlatformType *string `json:"platformType,omitempty" url:"platformType,omitempty"`
	// A string that describes the entity's exact model or type.
	SpecificType *string `json:"specificType,omitempty" url:"specificType,omitempty"`
	// The template used when creating this entity. Specifies minimum required components.
	Template *OntologyTemplate `json:"template,omitempty" url:"template,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (o *Ontology) GetPlatformType() *string {
	if o == nil {
		return nil
	}
	return o.PlatformType
}

func (o *Ontology) GetSpecificType() *string {
	if o == nil {
		return nil
	}
	return o.SpecificType
}

func (o *Ontology) GetTemplate() *OntologyTemplate {
	if o == nil {
		return nil
	}
	return o.Template
}

func (o *Ontology) GetExtraProperties() map[string]interface{} {
	if o == nil {
		return nil
	}
	return o.extraProperties
}

func (o *Ontology) require(field *big.Int) {
	next := new(big.Int)
	if o.explicitFields != nil {
		next.Set(o.explicitFields)
	}
	next.Or(next, field)
	o.explicitFields = next
}

// SetPlatformType sets the PlatformType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *Ontology) SetPlatformType(platformType *string) {
	o.PlatformType = platformType
	o.require(ontologyFieldPlatformType)
}

// SetSpecificType sets the SpecificType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *Ontology) SetSpecificType(specificType *string) {
	o.SpecificType = specificType
	o.require(ontologyFieldSpecificType)
}

// SetTemplate sets the Template field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *Ontology) SetTemplate(template *OntologyTemplate) {
	o.Template = template
	o.require(ontologyFieldTemplate)
}

func (o *Ontology) UnmarshalJSON(data []byte) error {
	type unmarshaler Ontology
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*o = Ontology(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *o)
	if err != nil {
		return err
	}
	o.extraProperties = extraProperties
	o.rawJSON = json.RawMessage(data)
	return nil
}

func (o *Ontology) MarshalJSON() ([]byte, error) {
	type embed Ontology
	var marshaler = struct {
		embed
	}{
		embed: embed(*o),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, o.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (o *Ontology) String() string {
	if o == nil {
		return "<nil>"
	}
	if len(o.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(o.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(o); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", o)
}

// The template used when creating this entity. Specifies minimum required components.
type OntologyTemplate string

const (
	OntologyTemplateTemplateInvalid               OntologyTemplate = "TEMPLATE_INVALID"
	OntologyTemplateTemplateTrack                 OntologyTemplate = "TEMPLATE_TRACK"
	OntologyTemplateTemplateSensorPointOfInterest OntologyTemplate = "TEMPLATE_SENSOR_POINT_OF_INTEREST"
	OntologyTemplateTemplateAsset                 OntologyTemplate = "TEMPLATE_ASSET"
	OntologyTemplateTemplateGeo                   OntologyTemplate = "TEMPLATE_GEO"
	OntologyTemplateTemplateSignalOfInterest      OntologyTemplate = "TEMPLATE_SIGNAL_OF_INTEREST"
)

func NewOntologyTemplateFromString(s string) (OntologyTemplate, error) {
	switch s {
	case "TEMPLATE_INVALID":
		return OntologyTemplateTemplateInvalid, nil
	case "TEMPLATE_TRACK":
		return OntologyTemplateTemplateTrack, nil
	case "TEMPLATE_SENSOR_POINT_OF_INTEREST":
		return OntologyTemplateTemplateSensorPointOfInterest, nil
	case "TEMPLATE_ASSET":
		return OntologyTemplateTemplateAsset, nil
	case "TEMPLATE_GEO":
		return OntologyTemplateTemplateGeo, nil
	case "TEMPLATE_SIGNAL_OF_INTEREST":
		return OntologyTemplateTemplateSignalOfInterest, nil
	}
	var t OntologyTemplate
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (o OntologyTemplate) Ptr() *OntologyTemplate {
	return &o
}

var (
	orbitFieldOrbitMeanElements = big.NewInt(1 << 0)
)

type Orbit struct {
	// Orbit Mean Elements data, analogous to the Orbit Mean Elements Message in CCSDS 502.0-B-3
	OrbitMeanElements *OrbitMeanElements `json:"orbitMeanElements,omitempty" url:"orbitMeanElements,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (o *Orbit) GetOrbitMeanElements() *OrbitMeanElements {
	if o == nil {
		return nil
	}
	return o.OrbitMeanElements
}

func (o *Orbit) GetExtraProperties() map[string]interface{} {
	if o == nil {
		return nil
	}
	return o.extraProperties
}

func (o *Orbit) require(field *big.Int) {
	next := new(big.Int)
	if o.explicitFields != nil {
		next.Set(o.explicitFields)
	}
	next.Or(next, field)
	o.explicitFields = next
}

// SetOrbitMeanElements sets the OrbitMeanElements field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *Orbit) SetOrbitMeanElements(orbitMeanElements *OrbitMeanElements) {
	o.OrbitMeanElements = orbitMeanElements
	o.require(orbitFieldOrbitMeanElements)
}

func (o *Orbit) UnmarshalJSON(data []byte) error {
	type unmarshaler Orbit
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*o = Orbit(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *o)
	if err != nil {
		return err
	}
	o.extraProperties = extraProperties
	o.rawJSON = json.RawMessage(data)
	return nil
}

func (o *Orbit) MarshalJSON() ([]byte, error) {
	type embed Orbit
	var marshaler = struct {
		embed
	}{
		embed: embed(*o),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, o.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (o *Orbit) String() string {
	if o == nil {
		return "<nil>"
	}
	if len(o.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(o.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(o); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", o)
}

var (
	orbitMeanElementsFieldMetadata              = big.NewInt(1 << 0)
	orbitMeanElementsFieldMeanKeplerianElements = big.NewInt(1 << 1)
	orbitMeanElementsFieldTleParameters         = big.NewInt(1 << 2)
)

// Orbit Mean Elements data, analogous to the Orbit Mean Elements Message in CCSDS 502.0-B-3
type OrbitMeanElements struct {
	Metadata              *OrbitMeanElementsMetadata `json:"metadata,omitempty" url:"metadata,omitempty"`
	MeanKeplerianElements *MeanKeplerianElements     `json:"meanKeplerianElements,omitempty" url:"meanKeplerianElements,omitempty"`
	TleParameters         *TleParameters             `json:"tleParameters,omitempty" url:"tleParameters,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (o *OrbitMeanElements) GetMetadata() *OrbitMeanElementsMetadata {
	if o == nil {
		return nil
	}
	return o.Metadata
}

func (o *OrbitMeanElements) GetMeanKeplerianElements() *MeanKeplerianElements {
	if o == nil {
		return nil
	}
	return o.MeanKeplerianElements
}

func (o *OrbitMeanElements) GetTleParameters() *TleParameters {
	if o == nil {
		return nil
	}
	return o.TleParameters
}

func (o *OrbitMeanElements) GetExtraProperties() map[string]interface{} {
	if o == nil {
		return nil
	}
	return o.extraProperties
}

func (o *OrbitMeanElements) require(field *big.Int) {
	next := new(big.Int)
	if o.explicitFields != nil {
		next.Set(o.explicitFields)
	}
	next.Or(next, field)
	o.explicitFields = next
}

// SetMetadata sets the Metadata field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OrbitMeanElements) SetMetadata(metadata *OrbitMeanElementsMetadata) {
	o.Metadata = metadata
	o.require(orbitMeanElementsFieldMetadata)
}

// SetMeanKeplerianElements sets the MeanKeplerianElements field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OrbitMeanElements) SetMeanKeplerianElements(meanKeplerianElements *MeanKeplerianElements) {
	o.MeanKeplerianElements = meanKeplerianElements
	o.require(orbitMeanElementsFieldMeanKeplerianElements)
}

// SetTleParameters sets the TleParameters field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OrbitMeanElements) SetTleParameters(tleParameters *TleParameters) {
	o.TleParameters = tleParameters
	o.require(orbitMeanElementsFieldTleParameters)
}

func (o *OrbitMeanElements) UnmarshalJSON(data []byte) error {
	type unmarshaler OrbitMeanElements
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*o = OrbitMeanElements(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *o)
	if err != nil {
		return err
	}
	o.extraProperties = extraProperties
	o.rawJSON = json.RawMessage(data)
	return nil
}

func (o *OrbitMeanElements) MarshalJSON() ([]byte, error) {
	type embed OrbitMeanElements
	var marshaler = struct {
		embed
	}{
		embed: embed(*o),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, o.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (o *OrbitMeanElements) String() string {
	if o == nil {
		return "<nil>"
	}
	if len(o.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(o.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(o); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", o)
}

var (
	orbitMeanElementsMetadataFieldCreationDate      = big.NewInt(1 << 0)
	orbitMeanElementsMetadataFieldOriginator        = big.NewInt(1 << 1)
	orbitMeanElementsMetadataFieldMessageID         = big.NewInt(1 << 2)
	orbitMeanElementsMetadataFieldRefFrame          = big.NewInt(1 << 3)
	orbitMeanElementsMetadataFieldRefFrameEpoch     = big.NewInt(1 << 4)
	orbitMeanElementsMetadataFieldMeanElementTheory = big.NewInt(1 << 5)
)

type OrbitMeanElementsMetadata struct {
	// Creation date/time in UTC
	CreationDate *time.Time `json:"creationDate,omitempty" url:"creationDate,omitempty"`
	// Creating agency or operator
	Originator *string `json:"originator,omitempty" url:"originator,omitempty"`
	// ID that uniquely identifies a message from a given originator.
	MessageID *string `json:"messageId,omitempty" url:"messageId,omitempty"`
	// Reference frame, assumed to be Earth-centered
	RefFrame *OrbitMeanElementsMetadataRefFrame `json:"refFrame,omitempty" url:"refFrame,omitempty"`
	// Reference frame epoch in UTC - mandatory only if not intrinsic to frame definition
	RefFrameEpoch     *time.Time                                  `json:"refFrameEpoch,omitempty" url:"refFrameEpoch,omitempty"`
	MeanElementTheory *OrbitMeanElementsMetadataMeanElementTheory `json:"meanElementTheory,omitempty" url:"meanElementTheory,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (o *OrbitMeanElementsMetadata) GetCreationDate() *time.Time {
	if o == nil {
		return nil
	}
	return o.CreationDate
}

func (o *OrbitMeanElementsMetadata) GetOriginator() *string {
	if o == nil {
		return nil
	}
	return o.Originator
}

func (o *OrbitMeanElementsMetadata) GetMessageID() *string {
	if o == nil {
		return nil
	}
	return o.MessageID
}

func (o *OrbitMeanElementsMetadata) GetRefFrame() *OrbitMeanElementsMetadataRefFrame {
	if o == nil {
		return nil
	}
	return o.RefFrame
}

func (o *OrbitMeanElementsMetadata) GetRefFrameEpoch() *time.Time {
	if o == nil {
		return nil
	}
	return o.RefFrameEpoch
}

func (o *OrbitMeanElementsMetadata) GetMeanElementTheory() *OrbitMeanElementsMetadataMeanElementTheory {
	if o == nil {
		return nil
	}
	return o.MeanElementTheory
}

func (o *OrbitMeanElementsMetadata) GetExtraProperties() map[string]interface{} {
	if o == nil {
		return nil
	}
	return o.extraProperties
}

func (o *OrbitMeanElementsMetadata) require(field *big.Int) {
	next := new(big.Int)
	if o.explicitFields != nil {
		next.Set(o.explicitFields)
	}
	next.Or(next, field)
	o.explicitFields = next
}

// SetCreationDate sets the CreationDate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OrbitMeanElementsMetadata) SetCreationDate(creationDate *time.Time) {
	o.CreationDate = creationDate
	o.require(orbitMeanElementsMetadataFieldCreationDate)
}

// SetOriginator sets the Originator field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OrbitMeanElementsMetadata) SetOriginator(originator *string) {
	o.Originator = originator
	o.require(orbitMeanElementsMetadataFieldOriginator)
}

// SetMessageID sets the MessageID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OrbitMeanElementsMetadata) SetMessageID(messageID *string) {
	o.MessageID = messageID
	o.require(orbitMeanElementsMetadataFieldMessageID)
}

// SetRefFrame sets the RefFrame field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OrbitMeanElementsMetadata) SetRefFrame(refFrame *OrbitMeanElementsMetadataRefFrame) {
	o.RefFrame = refFrame
	o.require(orbitMeanElementsMetadataFieldRefFrame)
}

// SetRefFrameEpoch sets the RefFrameEpoch field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OrbitMeanElementsMetadata) SetRefFrameEpoch(refFrameEpoch *time.Time) {
	o.RefFrameEpoch = refFrameEpoch
	o.require(orbitMeanElementsMetadataFieldRefFrameEpoch)
}

// SetMeanElementTheory sets the MeanElementTheory field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OrbitMeanElementsMetadata) SetMeanElementTheory(meanElementTheory *OrbitMeanElementsMetadataMeanElementTheory) {
	o.MeanElementTheory = meanElementTheory
	o.require(orbitMeanElementsMetadataFieldMeanElementTheory)
}

func (o *OrbitMeanElementsMetadata) UnmarshalJSON(data []byte) error {
	type embed OrbitMeanElementsMetadata
	var unmarshaler = struct {
		embed
		CreationDate  *internal.DateTime `json:"creationDate,omitempty"`
		RefFrameEpoch *internal.DateTime `json:"refFrameEpoch,omitempty"`
	}{
		embed: embed(*o),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*o = OrbitMeanElementsMetadata(unmarshaler.embed)
	o.CreationDate = unmarshaler.CreationDate.TimePtr()
	o.RefFrameEpoch = unmarshaler.RefFrameEpoch.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *o)
	if err != nil {
		return err
	}
	o.extraProperties = extraProperties
	o.rawJSON = json.RawMessage(data)
	return nil
}

func (o *OrbitMeanElementsMetadata) MarshalJSON() ([]byte, error) {
	type embed OrbitMeanElementsMetadata
	var marshaler = struct {
		embed
		CreationDate  *internal.DateTime `json:"creationDate,omitempty"`
		RefFrameEpoch *internal.DateTime `json:"refFrameEpoch,omitempty"`
	}{
		embed:         embed(*o),
		CreationDate:  internal.NewOptionalDateTime(o.CreationDate),
		RefFrameEpoch: internal.NewOptionalDateTime(o.RefFrameEpoch),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, o.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (o *OrbitMeanElementsMetadata) String() string {
	if o == nil {
		return "<nil>"
	}
	if len(o.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(o.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(o); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", o)
}

type OrbitMeanElementsMetadataMeanElementTheory string

const (
	OrbitMeanElementsMetadataMeanElementTheoryMeanElementTheoryInvalid OrbitMeanElementsMetadataMeanElementTheory = "MEAN_ELEMENT_THEORY_INVALID"
	OrbitMeanElementsMetadataMeanElementTheoryMeanElementTheorySgp4    OrbitMeanElementsMetadataMeanElementTheory = "MEAN_ELEMENT_THEORY_SGP4"
)

func NewOrbitMeanElementsMetadataMeanElementTheoryFromString(s string) (OrbitMeanElementsMetadataMeanElementTheory, error) {
	switch s {
	case "MEAN_ELEMENT_THEORY_INVALID":
		return OrbitMeanElementsMetadataMeanElementTheoryMeanElementTheoryInvalid, nil
	case "MEAN_ELEMENT_THEORY_SGP4":
		return OrbitMeanElementsMetadataMeanElementTheoryMeanElementTheorySgp4, nil
	}
	var t OrbitMeanElementsMetadataMeanElementTheory
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (o OrbitMeanElementsMetadataMeanElementTheory) Ptr() *OrbitMeanElementsMetadataMeanElementTheory {
	return &o
}

// Reference frame, assumed to be Earth-centered
type OrbitMeanElementsMetadataRefFrame string

const (
	OrbitMeanElementsMetadataRefFrameEciReferenceFrameInvalid OrbitMeanElementsMetadataRefFrame = "ECI_REFERENCE_FRAME_INVALID"
	OrbitMeanElementsMetadataRefFrameEciReferenceFrameTeme    OrbitMeanElementsMetadataRefFrame = "ECI_REFERENCE_FRAME_TEME"
)

func NewOrbitMeanElementsMetadataRefFrameFromString(s string) (OrbitMeanElementsMetadataRefFrame, error) {
	switch s {
	case "ECI_REFERENCE_FRAME_INVALID":
		return OrbitMeanElementsMetadataRefFrameEciReferenceFrameInvalid, nil
	case "ECI_REFERENCE_FRAME_TEME":
		return OrbitMeanElementsMetadataRefFrameEciReferenceFrameTeme, nil
	}
	var t OrbitMeanElementsMetadataRefFrame
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (o OrbitMeanElementsMetadataRefFrame) Ptr() *OrbitMeanElementsMetadataRefFrame {
	return &o
}

var (
	overrideFieldRequestID        = big.NewInt(1 << 0)
	overrideFieldFieldPath        = big.NewInt(1 << 1)
	overrideFieldMaskedFieldValue = big.NewInt(1 << 2)
	overrideFieldStatus           = big.NewInt(1 << 3)
	overrideFieldProvenance       = big.NewInt(1 << 4)
	overrideFieldType             = big.NewInt(1 << 5)
	overrideFieldRequestTimestamp = big.NewInt(1 << 6)
)

// Details about an override. Last write wins.
type Override struct {
	// override request id for an override request
	RequestID *string `json:"requestId,omitempty" url:"requestId,omitempty"`
	// proto field path which is the string representation of a field.
	//
	//	example: correlated.primary_entity_id would be primary_entity_id in correlated component
	FieldPath *string `json:"fieldPath,omitempty" url:"fieldPath,omitempty"`
	// new field value corresponding to field path. In the shape of an empty entity with only the changed value.
	//
	//	example: entity: { mil_view: { disposition: Disposition_DISPOSITION_HOSTILE } }
	MaskedFieldValue *Entity `json:"maskedFieldValue,omitempty" url:"maskedFieldValue,omitempty"`
	// status of the override
	Status     *OverrideStatus `json:"status,omitempty" url:"status,omitempty"`
	Provenance *Provenance     `json:"provenance,omitempty" url:"provenance,omitempty"`
	// The type of the override, defined by the stage of the entity lifecycle that the entity was in when the override
	//
	//	was requested.
	Type *OverrideType `json:"type,omitempty" url:"type,omitempty"`
	// Timestamp of the override request. The timestamp is generated by the Entity Manager instance that receives the request.
	RequestTimestamp *time.Time `json:"requestTimestamp,omitempty" url:"requestTimestamp,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (o *Override) GetRequestID() *string {
	if o == nil {
		return nil
	}
	return o.RequestID
}

func (o *Override) GetFieldPath() *string {
	if o == nil {
		return nil
	}
	return o.FieldPath
}

func (o *Override) GetMaskedFieldValue() *Entity {
	if o == nil {
		return nil
	}
	return o.MaskedFieldValue
}

func (o *Override) GetStatus() *OverrideStatus {
	if o == nil {
		return nil
	}
	return o.Status
}

func (o *Override) GetProvenance() *Provenance {
	if o == nil {
		return nil
	}
	return o.Provenance
}

func (o *Override) GetType() *OverrideType {
	if o == nil {
		return nil
	}
	return o.Type
}

func (o *Override) GetRequestTimestamp() *time.Time {
	if o == nil {
		return nil
	}
	return o.RequestTimestamp
}

func (o *Override) GetExtraProperties() map[string]interface{} {
	if o == nil {
		return nil
	}
	return o.extraProperties
}

func (o *Override) require(field *big.Int) {
	next := new(big.Int)
	if o.explicitFields != nil {
		next.Set(o.explicitFields)
	}
	next.Or(next, field)
	o.explicitFields = next
}

// SetRequestID sets the RequestID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *Override) SetRequestID(requestID *string) {
	o.RequestID = requestID
	o.require(overrideFieldRequestID)
}

// SetFieldPath sets the FieldPath field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *Override) SetFieldPath(fieldPath *string) {
	o.FieldPath = fieldPath
	o.require(overrideFieldFieldPath)
}

// SetMaskedFieldValue sets the MaskedFieldValue field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *Override) SetMaskedFieldValue(maskedFieldValue *Entity) {
	o.MaskedFieldValue = maskedFieldValue
	o.require(overrideFieldMaskedFieldValue)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *Override) SetStatus(status *OverrideStatus) {
	o.Status = status
	o.require(overrideFieldStatus)
}

// SetProvenance sets the Provenance field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *Override) SetProvenance(provenance *Provenance) {
	o.Provenance = provenance
	o.require(overrideFieldProvenance)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *Override) SetType(type_ *OverrideType) {
	o.Type = type_
	o.require(overrideFieldType)
}

// SetRequestTimestamp sets the RequestTimestamp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *Override) SetRequestTimestamp(requestTimestamp *time.Time) {
	o.RequestTimestamp = requestTimestamp
	o.require(overrideFieldRequestTimestamp)
}

func (o *Override) UnmarshalJSON(data []byte) error {
	type embed Override
	var unmarshaler = struct {
		embed
		RequestTimestamp *internal.DateTime `json:"requestTimestamp,omitempty"`
	}{
		embed: embed(*o),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*o = Override(unmarshaler.embed)
	o.RequestTimestamp = unmarshaler.RequestTimestamp.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *o)
	if err != nil {
		return err
	}
	o.extraProperties = extraProperties
	o.rawJSON = json.RawMessage(data)
	return nil
}

func (o *Override) MarshalJSON() ([]byte, error) {
	type embed Override
	var marshaler = struct {
		embed
		RequestTimestamp *internal.DateTime `json:"requestTimestamp,omitempty"`
	}{
		embed:            embed(*o),
		RequestTimestamp: internal.NewOptionalDateTime(o.RequestTimestamp),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, o.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (o *Override) String() string {
	if o == nil {
		return "<nil>"
	}
	if len(o.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(o.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(o); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", o)
}

// status of the override
type OverrideStatus string

const (
	OverrideStatusOverrideStatusInvalid         OverrideStatus = "OVERRIDE_STATUS_INVALID"
	OverrideStatusOverrideStatusApplied         OverrideStatus = "OVERRIDE_STATUS_APPLIED"
	OverrideStatusOverrideStatusPending         OverrideStatus = "OVERRIDE_STATUS_PENDING"
	OverrideStatusOverrideStatusTimeout         OverrideStatus = "OVERRIDE_STATUS_TIMEOUT"
	OverrideStatusOverrideStatusRejected        OverrideStatus = "OVERRIDE_STATUS_REJECTED"
	OverrideStatusOverrideStatusDeletionPending OverrideStatus = "OVERRIDE_STATUS_DELETION_PENDING"
)

func NewOverrideStatusFromString(s string) (OverrideStatus, error) {
	switch s {
	case "OVERRIDE_STATUS_INVALID":
		return OverrideStatusOverrideStatusInvalid, nil
	case "OVERRIDE_STATUS_APPLIED":
		return OverrideStatusOverrideStatusApplied, nil
	case "OVERRIDE_STATUS_PENDING":
		return OverrideStatusOverrideStatusPending, nil
	case "OVERRIDE_STATUS_TIMEOUT":
		return OverrideStatusOverrideStatusTimeout, nil
	case "OVERRIDE_STATUS_REJECTED":
		return OverrideStatusOverrideStatusRejected, nil
	case "OVERRIDE_STATUS_DELETION_PENDING":
		return OverrideStatusOverrideStatusDeletionPending, nil
	}
	var t OverrideStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (o OverrideStatus) Ptr() *OverrideStatus {
	return &o
}

// The type of the override, defined by the stage of the entity lifecycle that the entity was in when the override
//
//	was requested.
type OverrideType string

const (
	OverrideTypeOverrideTypeInvalid    OverrideType = "OVERRIDE_TYPE_INVALID"
	OverrideTypeOverrideTypeLive       OverrideType = "OVERRIDE_TYPE_LIVE"
	OverrideTypeOverrideTypePostExpiry OverrideType = "OVERRIDE_TYPE_POST_EXPIRY"
)

func NewOverrideTypeFromString(s string) (OverrideType, error) {
	switch s {
	case "OVERRIDE_TYPE_INVALID":
		return OverrideTypeOverrideTypeInvalid, nil
	case "OVERRIDE_TYPE_LIVE":
		return OverrideTypeOverrideTypeLive, nil
	case "OVERRIDE_TYPE_POST_EXPIRY":
		return OverrideTypeOverrideTypePostExpiry, nil
	}
	var t OverrideType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (o OverrideType) Ptr() *OverrideType {
	return &o
}

var (
	overridesFieldOverride = big.NewInt(1 << 0)
)

// Metadata about entity overrides present.
type Overrides struct {
	Override []*Override `json:"override,omitempty" url:"override,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (o *Overrides) GetOverride() []*Override {
	if o == nil {
		return nil
	}
	return o.Override
}

func (o *Overrides) GetExtraProperties() map[string]interface{} {
	if o == nil {
		return nil
	}
	return o.extraProperties
}

func (o *Overrides) require(field *big.Int) {
	next := new(big.Int)
	if o.explicitFields != nil {
		next.Set(o.explicitFields)
	}
	next.Or(next, field)
	o.explicitFields = next
}

// SetOverride sets the Override field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *Overrides) SetOverride(override []*Override) {
	o.Override = override
	o.require(overridesFieldOverride)
}

func (o *Overrides) UnmarshalJSON(data []byte) error {
	type unmarshaler Overrides
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*o = Overrides(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *o)
	if err != nil {
		return err
	}
	o.extraProperties = extraProperties
	o.rawJSON = json.RawMessage(data)
	return nil
}

func (o *Overrides) MarshalJSON() ([]byte, error) {
	type embed Overrides
	var marshaler = struct {
		embed
	}{
		embed: embed(*o),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, o.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (o *Overrides) String() string {
	if o == nil {
		return "<nil>"
	}
	if len(o.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(o.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(o); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", o)
}

var (
	payloadFieldConfig = big.NewInt(1 << 0)
)

// Individual payload configuration.
type Payload struct {
	Config *PayloadConfiguration `json:"config,omitempty" url:"config,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (p *Payload) GetConfig() *PayloadConfiguration {
	if p == nil {
		return nil
	}
	return p.Config
}

func (p *Payload) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p *Payload) require(field *big.Int) {
	next := new(big.Int)
	if p.explicitFields != nil {
		next.Set(p.explicitFields)
	}
	next.Or(next, field)
	p.explicitFields = next
}

// SetConfig sets the Config field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *Payload) SetConfig(config *PayloadConfiguration) {
	p.Config = config
	p.require(payloadFieldConfig)
}

func (p *Payload) UnmarshalJSON(data []byte) error {
	type unmarshaler Payload
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*p = Payload(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *p)
	if err != nil {
		return err
	}
	p.extraProperties = extraProperties
	p.rawJSON = json.RawMessage(data)
	return nil
}

func (p *Payload) MarshalJSON() ([]byte, error) {
	type embed Payload
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, p.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (p *Payload) String() string {
	if p == nil {
		return "<nil>"
	}
	if len(p.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(p.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(p); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", p)
}

var (
	payloadConfigurationFieldCapabilityID            = big.NewInt(1 << 0)
	payloadConfigurationFieldQuantity                = big.NewInt(1 << 1)
	payloadConfigurationFieldEffectiveEnvironment    = big.NewInt(1 << 2)
	payloadConfigurationFieldPayloadOperationalState = big.NewInt(1 << 3)
	payloadConfigurationFieldPayloadDescription      = big.NewInt(1 << 4)
)

type PayloadConfiguration struct {
	// Identifying ID for the capability.
	//
	//	This ID may be used multiple times to represent payloads that are the same capability but have different operational states
	CapabilityID *string `json:"capabilityId,omitempty" url:"capabilityId,omitempty"`
	// The number of payloads currently available in the configuration.
	Quantity *int `json:"quantity,omitempty" url:"quantity,omitempty"`
	// The target environments the configuration is effective against.
	EffectiveEnvironment []PayloadConfigurationEffectiveEnvironmentItem `json:"effectiveEnvironment,omitempty" url:"effectiveEnvironment,omitempty"`
	// The operational state of this payload.
	PayloadOperationalState *PayloadConfigurationPayloadOperationalState `json:"payloadOperationalState,omitempty" url:"payloadOperationalState,omitempty"`
	// A human readable description of the payload
	PayloadDescription *string `json:"payloadDescription,omitempty" url:"payloadDescription,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (p *PayloadConfiguration) GetCapabilityID() *string {
	if p == nil {
		return nil
	}
	return p.CapabilityID
}

func (p *PayloadConfiguration) GetQuantity() *int {
	if p == nil {
		return nil
	}
	return p.Quantity
}

func (p *PayloadConfiguration) GetEffectiveEnvironment() []PayloadConfigurationEffectiveEnvironmentItem {
	if p == nil {
		return nil
	}
	return p.EffectiveEnvironment
}

func (p *PayloadConfiguration) GetPayloadOperationalState() *PayloadConfigurationPayloadOperationalState {
	if p == nil {
		return nil
	}
	return p.PayloadOperationalState
}

func (p *PayloadConfiguration) GetPayloadDescription() *string {
	if p == nil {
		return nil
	}
	return p.PayloadDescription
}

func (p *PayloadConfiguration) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p *PayloadConfiguration) require(field *big.Int) {
	next := new(big.Int)
	if p.explicitFields != nil {
		next.Set(p.explicitFields)
	}
	next.Or(next, field)
	p.explicitFields = next
}

// SetCapabilityID sets the CapabilityID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PayloadConfiguration) SetCapabilityID(capabilityID *string) {
	p.CapabilityID = capabilityID
	p.require(payloadConfigurationFieldCapabilityID)
}

// SetQuantity sets the Quantity field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PayloadConfiguration) SetQuantity(quantity *int) {
	p.Quantity = quantity
	p.require(payloadConfigurationFieldQuantity)
}

// SetEffectiveEnvironment sets the EffectiveEnvironment field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PayloadConfiguration) SetEffectiveEnvironment(effectiveEnvironment []PayloadConfigurationEffectiveEnvironmentItem) {
	p.EffectiveEnvironment = effectiveEnvironment
	p.require(payloadConfigurationFieldEffectiveEnvironment)
}

// SetPayloadOperationalState sets the PayloadOperationalState field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PayloadConfiguration) SetPayloadOperationalState(payloadOperationalState *PayloadConfigurationPayloadOperationalState) {
	p.PayloadOperationalState = payloadOperationalState
	p.require(payloadConfigurationFieldPayloadOperationalState)
}

// SetPayloadDescription sets the PayloadDescription field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PayloadConfiguration) SetPayloadDescription(payloadDescription *string) {
	p.PayloadDescription = payloadDescription
	p.require(payloadConfigurationFieldPayloadDescription)
}

func (p *PayloadConfiguration) UnmarshalJSON(data []byte) error {
	type unmarshaler PayloadConfiguration
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*p = PayloadConfiguration(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *p)
	if err != nil {
		return err
	}
	p.extraProperties = extraProperties
	p.rawJSON = json.RawMessage(data)
	return nil
}

func (p *PayloadConfiguration) MarshalJSON() ([]byte, error) {
	type embed PayloadConfiguration
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, p.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (p *PayloadConfiguration) String() string {
	if p == nil {
		return "<nil>"
	}
	if len(p.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(p.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(p); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", p)
}

type PayloadConfigurationEffectiveEnvironmentItem string

const (
	PayloadConfigurationEffectiveEnvironmentItemEnvironmentUnknown    PayloadConfigurationEffectiveEnvironmentItem = "ENVIRONMENT_UNKNOWN"
	PayloadConfigurationEffectiveEnvironmentItemEnvironmentAir        PayloadConfigurationEffectiveEnvironmentItem = "ENVIRONMENT_AIR"
	PayloadConfigurationEffectiveEnvironmentItemEnvironmentSurface    PayloadConfigurationEffectiveEnvironmentItem = "ENVIRONMENT_SURFACE"
	PayloadConfigurationEffectiveEnvironmentItemEnvironmentSubSurface PayloadConfigurationEffectiveEnvironmentItem = "ENVIRONMENT_SUB_SURFACE"
	PayloadConfigurationEffectiveEnvironmentItemEnvironmentLand       PayloadConfigurationEffectiveEnvironmentItem = "ENVIRONMENT_LAND"
	PayloadConfigurationEffectiveEnvironmentItemEnvironmentSpace      PayloadConfigurationEffectiveEnvironmentItem = "ENVIRONMENT_SPACE"
)

func NewPayloadConfigurationEffectiveEnvironmentItemFromString(s string) (PayloadConfigurationEffectiveEnvironmentItem, error) {
	switch s {
	case "ENVIRONMENT_UNKNOWN":
		return PayloadConfigurationEffectiveEnvironmentItemEnvironmentUnknown, nil
	case "ENVIRONMENT_AIR":
		return PayloadConfigurationEffectiveEnvironmentItemEnvironmentAir, nil
	case "ENVIRONMENT_SURFACE":
		return PayloadConfigurationEffectiveEnvironmentItemEnvironmentSurface, nil
	case "ENVIRONMENT_SUB_SURFACE":
		return PayloadConfigurationEffectiveEnvironmentItemEnvironmentSubSurface, nil
	case "ENVIRONMENT_LAND":
		return PayloadConfigurationEffectiveEnvironmentItemEnvironmentLand, nil
	case "ENVIRONMENT_SPACE":
		return PayloadConfigurationEffectiveEnvironmentItemEnvironmentSpace, nil
	}
	var t PayloadConfigurationEffectiveEnvironmentItem
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (p PayloadConfigurationEffectiveEnvironmentItem) Ptr() *PayloadConfigurationEffectiveEnvironmentItem {
	return &p
}

// The operational state of this payload.
type PayloadConfigurationPayloadOperationalState string

const (
	PayloadConfigurationPayloadOperationalStatePayloadOperationalStateInvalid        PayloadConfigurationPayloadOperationalState = "PAYLOAD_OPERATIONAL_STATE_INVALID"
	PayloadConfigurationPayloadOperationalStatePayloadOperationalStateOff            PayloadConfigurationPayloadOperationalState = "PAYLOAD_OPERATIONAL_STATE_OFF"
	PayloadConfigurationPayloadOperationalStatePayloadOperationalStateNonOperational PayloadConfigurationPayloadOperationalState = "PAYLOAD_OPERATIONAL_STATE_NON_OPERATIONAL"
	PayloadConfigurationPayloadOperationalStatePayloadOperationalStateDegraded       PayloadConfigurationPayloadOperationalState = "PAYLOAD_OPERATIONAL_STATE_DEGRADED"
	PayloadConfigurationPayloadOperationalStatePayloadOperationalStateOperational    PayloadConfigurationPayloadOperationalState = "PAYLOAD_OPERATIONAL_STATE_OPERATIONAL"
	PayloadConfigurationPayloadOperationalStatePayloadOperationalStateOutOfService   PayloadConfigurationPayloadOperationalState = "PAYLOAD_OPERATIONAL_STATE_OUT_OF_SERVICE"
	PayloadConfigurationPayloadOperationalStatePayloadOperationalStateUnknown        PayloadConfigurationPayloadOperationalState = "PAYLOAD_OPERATIONAL_STATE_UNKNOWN"
)

func NewPayloadConfigurationPayloadOperationalStateFromString(s string) (PayloadConfigurationPayloadOperationalState, error) {
	switch s {
	case "PAYLOAD_OPERATIONAL_STATE_INVALID":
		return PayloadConfigurationPayloadOperationalStatePayloadOperationalStateInvalid, nil
	case "PAYLOAD_OPERATIONAL_STATE_OFF":
		return PayloadConfigurationPayloadOperationalStatePayloadOperationalStateOff, nil
	case "PAYLOAD_OPERATIONAL_STATE_NON_OPERATIONAL":
		return PayloadConfigurationPayloadOperationalStatePayloadOperationalStateNonOperational, nil
	case "PAYLOAD_OPERATIONAL_STATE_DEGRADED":
		return PayloadConfigurationPayloadOperationalStatePayloadOperationalStateDegraded, nil
	case "PAYLOAD_OPERATIONAL_STATE_OPERATIONAL":
		return PayloadConfigurationPayloadOperationalStatePayloadOperationalStateOperational, nil
	case "PAYLOAD_OPERATIONAL_STATE_OUT_OF_SERVICE":
		return PayloadConfigurationPayloadOperationalStatePayloadOperationalStateOutOfService, nil
	case "PAYLOAD_OPERATIONAL_STATE_UNKNOWN":
		return PayloadConfigurationPayloadOperationalStatePayloadOperationalStateUnknown, nil
	}
	var t PayloadConfigurationPayloadOperationalState
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (p PayloadConfigurationPayloadOperationalState) Ptr() *PayloadConfigurationPayloadOperationalState {
	return &p
}

var (
	payloadsFieldPayloadConfigurations = big.NewInt(1 << 0)
)

// List of payloads available for an entity.
type Payloads struct {
	PayloadConfigurations []*Payload `json:"payloadConfigurations,omitempty" url:"payloadConfigurations,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (p *Payloads) GetPayloadConfigurations() []*Payload {
	if p == nil {
		return nil
	}
	return p.PayloadConfigurations
}

func (p *Payloads) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p *Payloads) require(field *big.Int) {
	next := new(big.Int)
	if p.explicitFields != nil {
		next.Set(p.explicitFields)
	}
	next.Or(next, field)
	p.explicitFields = next
}

// SetPayloadConfigurations sets the PayloadConfigurations field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *Payloads) SetPayloadConfigurations(payloadConfigurations []*Payload) {
	p.PayloadConfigurations = payloadConfigurations
	p.require(payloadsFieldPayloadConfigurations)
}

func (p *Payloads) UnmarshalJSON(data []byte) error {
	type unmarshaler Payloads
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*p = Payloads(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *p)
	if err != nil {
		return err
	}
	p.extraProperties = extraProperties
	p.rawJSON = json.RawMessage(data)
	return nil
}

func (p *Payloads) MarshalJSON() ([]byte, error) {
	type embed Payloads
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, p.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (p *Payloads) String() string {
	if p == nil {
		return "<nil>"
	}
	if len(p.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(p.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(p); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", p)
}

// Describes a PlatformSubcomponents group type. Comprised of entities which
//
//	are subcomponents of the parent platform and the parent platform itself.
//	Subcomponents are assumed to be positionally related to the parent group.
//	relationship to a radar entity.
type PlatformSubcomponents struct {

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (p *PlatformSubcomponents) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p *PlatformSubcomponents) require(field *big.Int) {
	next := new(big.Int)
	if p.explicitFields != nil {
		next.Set(p.explicitFields)
	}
	next.Or(next, field)
	p.explicitFields = next
}

func (p *PlatformSubcomponents) UnmarshalJSON(data []byte) error {
	type unmarshaler PlatformSubcomponents
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*p = PlatformSubcomponents(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *p)
	if err != nil {
		return err
	}
	p.extraProperties = extraProperties
	p.rawJSON = json.RawMessage(data)
	return nil
}

func (p *PlatformSubcomponents) MarshalJSON() ([]byte, error) {
	type embed PlatformSubcomponents
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, p.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (p *PlatformSubcomponents) String() string {
	if p == nil {
		return "<nil>"
	}
	if len(p.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(p.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(p); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", p)
}

var (
	poseFieldPos    = big.NewInt(1 << 0)
	poseFieldAttEnu = big.NewInt(1 << 1)
)

type Pose struct {
	// Geospatial location defined by this Pose.
	Pos *Lla `json:"pos,omitempty" url:"pos,omitempty"`
	// The quaternion to transform a point in the Pose frame to the ENU frame. The Pose frame could be Body, Turret,
	//
	//	etc and is determined by the context in which this Pose is used.
	//	The normal convention for defining orientation is to list the frames of transformation, for example
	//	att_gimbal_to_enu is the quaternion which transforms a point in the gimbal frame to the body frame, but
	//	in this case we truncate to att_enu because the Pose frame isn't defined. A potentially better name for this
	//	field would have been att_pose_to_enu.
	//
	//	Implementations of this quaternion should left multiply this quaternion to transform a point from the Pose frame
	//	to the enu frame.
	//
	//	Point<Pose\> posePt{1,0,0};
	//	Rotation<Enu, Pose\> attPoseToEnu{};
	//	Point<Enu\> = attPoseToEnu*posePt;
	//
	//	This transformed point represents some vector in ENU space that is aligned with the x axis of the attPoseToEnu
	//	matrix.
	//
	//	An alternative matrix expression is as follows:
	//	ptEnu = M x ptPose
	AttEnu *Quaternion `json:"attEnu,omitempty" url:"attEnu,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (p *Pose) GetPos() *Lla {
	if p == nil {
		return nil
	}
	return p.Pos
}

func (p *Pose) GetAttEnu() *Quaternion {
	if p == nil {
		return nil
	}
	return p.AttEnu
}

func (p *Pose) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p *Pose) require(field *big.Int) {
	next := new(big.Int)
	if p.explicitFields != nil {
		next.Set(p.explicitFields)
	}
	next.Or(next, field)
	p.explicitFields = next
}

// SetPos sets the Pos field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *Pose) SetPos(pos *Lla) {
	p.Pos = pos
	p.require(poseFieldPos)
}

// SetAttEnu sets the AttEnu field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *Pose) SetAttEnu(attEnu *Quaternion) {
	p.AttEnu = attEnu
	p.require(poseFieldAttEnu)
}

func (p *Pose) UnmarshalJSON(data []byte) error {
	type unmarshaler Pose
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*p = Pose(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *p)
	if err != nil {
		return err
	}
	p.extraProperties = extraProperties
	p.rawJSON = json.RawMessage(data)
	return nil
}

func (p *Pose) MarshalJSON() ([]byte, error) {
	type embed Pose
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, p.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (p *Pose) String() string {
	if p == nil {
		return "<nil>"
	}
	if len(p.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(p.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(p); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", p)
}

var (
	positionFieldLatitudeDegrees     = big.NewInt(1 << 0)
	positionFieldLongitudeDegrees    = big.NewInt(1 << 1)
	positionFieldAltitudeHaeMeters   = big.NewInt(1 << 2)
	positionFieldAltitudeAglMeters   = big.NewInt(1 << 3)
	positionFieldAltitudeAsfMeters   = big.NewInt(1 << 4)
	positionFieldPressureDepthMeters = big.NewInt(1 << 5)
)

// WGS84 position. Position includes four altitude references.
//
//	The data model does not currently support Mean Sea Level (MSL) references,
//	such as the Earth Gravitational Model 1996 (EGM-96) and the Earth Gravitational Model 2008 (EGM-08).
//	If the only altitude reference available to your integration is MSL, convert it to
//	Height Above Ellipsoid (HAE) and populate the altitude_hae_meters field.
type Position struct {
	// WGS84 geodetic latitude in decimal degrees.
	LatitudeDegrees *float64 `json:"latitudeDegrees,omitempty" url:"latitudeDegrees,omitempty"`
	// WGS84 longitude in decimal degrees.
	LongitudeDegrees *float64 `json:"longitudeDegrees,omitempty" url:"longitudeDegrees,omitempty"`
	// altitude as height above ellipsoid (WGS84) in meters. DoubleValue wrapper is used to distinguish optional from
	//
	//	default 0.
	AltitudeHaeMeters *float64 `json:"altitudeHaeMeters,omitempty" url:"altitudeHaeMeters,omitempty"`
	// Altitude as AGL (Above Ground Level) if the upstream data source has this value set. This value represents the
	//
	//	entity's height above the terrain. This is typically measured with a radar altimeter or by using a terrain tile
	//	set lookup. If the value is not set from the upstream, this value is not set.
	AltitudeAglMeters *float64 `json:"altitudeAglMeters,omitempty" url:"altitudeAglMeters,omitempty"`
	// Altitude as ASF (Above Sea Floor) if the upstream data source has this value set. If the value is not set from the upstream, this value is
	//
	//	not set.
	AltitudeAsfMeters *float64 `json:"altitudeAsfMeters,omitempty" url:"altitudeAsfMeters,omitempty"`
	// The depth of the entity from the surface of the water through sensor measurements based on differential pressure
	//
	//	between the interior and exterior of the vessel. If the value is not set from the upstream, this value is not set.
	PressureDepthMeters *float64 `json:"pressureDepthMeters,omitempty" url:"pressureDepthMeters,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (p *Position) GetLatitudeDegrees() *float64 {
	if p == nil {
		return nil
	}
	return p.LatitudeDegrees
}

func (p *Position) GetLongitudeDegrees() *float64 {
	if p == nil {
		return nil
	}
	return p.LongitudeDegrees
}

func (p *Position) GetAltitudeHaeMeters() *float64 {
	if p == nil {
		return nil
	}
	return p.AltitudeHaeMeters
}

func (p *Position) GetAltitudeAglMeters() *float64 {
	if p == nil {
		return nil
	}
	return p.AltitudeAglMeters
}

func (p *Position) GetAltitudeAsfMeters() *float64 {
	if p == nil {
		return nil
	}
	return p.AltitudeAsfMeters
}

func (p *Position) GetPressureDepthMeters() *float64 {
	if p == nil {
		return nil
	}
	return p.PressureDepthMeters
}

func (p *Position) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p *Position) require(field *big.Int) {
	next := new(big.Int)
	if p.explicitFields != nil {
		next.Set(p.explicitFields)
	}
	next.Or(next, field)
	p.explicitFields = next
}

// SetLatitudeDegrees sets the LatitudeDegrees field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *Position) SetLatitudeDegrees(latitudeDegrees *float64) {
	p.LatitudeDegrees = latitudeDegrees
	p.require(positionFieldLatitudeDegrees)
}

// SetLongitudeDegrees sets the LongitudeDegrees field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *Position) SetLongitudeDegrees(longitudeDegrees *float64) {
	p.LongitudeDegrees = longitudeDegrees
	p.require(positionFieldLongitudeDegrees)
}

// SetAltitudeHaeMeters sets the AltitudeHaeMeters field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *Position) SetAltitudeHaeMeters(altitudeHaeMeters *float64) {
	p.AltitudeHaeMeters = altitudeHaeMeters
	p.require(positionFieldAltitudeHaeMeters)
}

// SetAltitudeAglMeters sets the AltitudeAglMeters field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *Position) SetAltitudeAglMeters(altitudeAglMeters *float64) {
	p.AltitudeAglMeters = altitudeAglMeters
	p.require(positionFieldAltitudeAglMeters)
}

// SetAltitudeAsfMeters sets the AltitudeAsfMeters field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *Position) SetAltitudeAsfMeters(altitudeAsfMeters *float64) {
	p.AltitudeAsfMeters = altitudeAsfMeters
	p.require(positionFieldAltitudeAsfMeters)
}

// SetPressureDepthMeters sets the PressureDepthMeters field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *Position) SetPressureDepthMeters(pressureDepthMeters *float64) {
	p.PressureDepthMeters = pressureDepthMeters
	p.require(positionFieldPressureDepthMeters)
}

func (p *Position) UnmarshalJSON(data []byte) error {
	type unmarshaler Position
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*p = Position(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *p)
	if err != nil {
		return err
	}
	p.extraProperties = extraProperties
	p.rawJSON = json.RawMessage(data)
	return nil
}

func (p *Position) MarshalJSON() ([]byte, error) {
	type embed Position
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, p.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (p *Position) String() string {
	if p == nil {
		return "<nil>"
	}
	if len(p.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(p.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(p); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", p)
}

var (
	powerLevelFieldCapacity             = big.NewInt(1 << 0)
	powerLevelFieldRemaining            = big.NewInt(1 << 1)
	powerLevelFieldPercentRemaining     = big.NewInt(1 << 2)
	powerLevelFieldVoltage              = big.NewInt(1 << 3)
	powerLevelFieldCurrentAmps          = big.NewInt(1 << 4)
	powerLevelFieldRunTimeToEmptyMins   = big.NewInt(1 << 5)
	powerLevelFieldConsumptionRateLPerS = big.NewInt(1 << 6)
)

// Represents the power level of a system.
type PowerLevel struct {
	// Total power capacity of the system.
	Capacity *float64 `json:"capacity,omitempty" url:"capacity,omitempty"`
	// Remaining power capacity of the system.
	Remaining *float64 `json:"remaining,omitempty" url:"remaining,omitempty"`
	// Percent of power remaining.
	PercentRemaining *float64 `json:"percentRemaining,omitempty" url:"percentRemaining,omitempty"`
	// Voltage of the power source subsystem, as reported by the power source. If the source does not report this value
	//
	//	this field will be null.
	Voltage *float64 `json:"voltage,omitempty" url:"voltage,omitempty"`
	// Current in amps of the power source subsystem, as reported by the power source. If the source does not
	//
	//	report this value this field will be null.
	CurrentAmps *float64 `json:"currentAmps,omitempty" url:"currentAmps,omitempty"`
	// Estimated minutes until empty. Calculated with consumption at the moment, as reported by the power source. If the source does not
	//
	//	report this value this field will be null.
	RunTimeToEmptyMins *float64 `json:"runTimeToEmptyMins,omitempty" url:"runTimeToEmptyMins,omitempty"`
	// Fuel consumption rate in liters per second.
	ConsumptionRateLPerS *float64 `json:"consumptionRateLPerS,omitempty" url:"consumptionRateLPerS,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (p *PowerLevel) GetCapacity() *float64 {
	if p == nil {
		return nil
	}
	return p.Capacity
}

func (p *PowerLevel) GetRemaining() *float64 {
	if p == nil {
		return nil
	}
	return p.Remaining
}

func (p *PowerLevel) GetPercentRemaining() *float64 {
	if p == nil {
		return nil
	}
	return p.PercentRemaining
}

func (p *PowerLevel) GetVoltage() *float64 {
	if p == nil {
		return nil
	}
	return p.Voltage
}

func (p *PowerLevel) GetCurrentAmps() *float64 {
	if p == nil {
		return nil
	}
	return p.CurrentAmps
}

func (p *PowerLevel) GetRunTimeToEmptyMins() *float64 {
	if p == nil {
		return nil
	}
	return p.RunTimeToEmptyMins
}

func (p *PowerLevel) GetConsumptionRateLPerS() *float64 {
	if p == nil {
		return nil
	}
	return p.ConsumptionRateLPerS
}

func (p *PowerLevel) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p *PowerLevel) require(field *big.Int) {
	next := new(big.Int)
	if p.explicitFields != nil {
		next.Set(p.explicitFields)
	}
	next.Or(next, field)
	p.explicitFields = next
}

// SetCapacity sets the Capacity field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PowerLevel) SetCapacity(capacity *float64) {
	p.Capacity = capacity
	p.require(powerLevelFieldCapacity)
}

// SetRemaining sets the Remaining field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PowerLevel) SetRemaining(remaining *float64) {
	p.Remaining = remaining
	p.require(powerLevelFieldRemaining)
}

// SetPercentRemaining sets the PercentRemaining field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PowerLevel) SetPercentRemaining(percentRemaining *float64) {
	p.PercentRemaining = percentRemaining
	p.require(powerLevelFieldPercentRemaining)
}

// SetVoltage sets the Voltage field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PowerLevel) SetVoltage(voltage *float64) {
	p.Voltage = voltage
	p.require(powerLevelFieldVoltage)
}

// SetCurrentAmps sets the CurrentAmps field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PowerLevel) SetCurrentAmps(currentAmps *float64) {
	p.CurrentAmps = currentAmps
	p.require(powerLevelFieldCurrentAmps)
}

// SetRunTimeToEmptyMins sets the RunTimeToEmptyMins field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PowerLevel) SetRunTimeToEmptyMins(runTimeToEmptyMins *float64) {
	p.RunTimeToEmptyMins = runTimeToEmptyMins
	p.require(powerLevelFieldRunTimeToEmptyMins)
}

// SetConsumptionRateLPerS sets the ConsumptionRateLPerS field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PowerLevel) SetConsumptionRateLPerS(consumptionRateLPerS *float64) {
	p.ConsumptionRateLPerS = consumptionRateLPerS
	p.require(powerLevelFieldConsumptionRateLPerS)
}

func (p *PowerLevel) UnmarshalJSON(data []byte) error {
	type unmarshaler PowerLevel
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*p = PowerLevel(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *p)
	if err != nil {
		return err
	}
	p.extraProperties = extraProperties
	p.rawJSON = json.RawMessage(data)
	return nil
}

func (p *PowerLevel) MarshalJSON() ([]byte, error) {
	type embed PowerLevel
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, p.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (p *PowerLevel) String() string {
	if p == nil {
		return "<nil>"
	}
	if len(p.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(p.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(p); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", p)
}

var (
	powerSourceFieldPowerStatus = big.NewInt(1 << 0)
	powerSourceFieldPowerType   = big.NewInt(1 << 1)
	powerSourceFieldPowerLevel  = big.NewInt(1 << 2)
	powerSourceFieldMessages    = big.NewInt(1 << 3)
	powerSourceFieldOffloadable = big.NewInt(1 << 4)
)

// Represents the state of a single power source that is connected to this entity.
type PowerSource struct {
	// Status of the power source.
	PowerStatus *PowerSourcePowerStatus `json:"powerStatus,omitempty" url:"powerStatus,omitempty"`
	// Used to determine the type of power source.
	PowerType *PowerSourcePowerType `json:"powerType,omitempty" url:"powerType,omitempty"`
	// Power level of the system. If absent, the power level is assumed to be unknown.
	PowerLevel *PowerLevel `json:"powerLevel,omitempty" url:"powerLevel,omitempty"`
	// Set of human-readable messages with status of the power system. Typically this would be used in an error state
	//
	//	to provide additional error information. This can also be used for informational messages.
	Messages []string `json:"messages,omitempty" url:"messages,omitempty"`
	// Whether the power source is offloadable. If the value is missing (as opposed to false) then the entity does not
	//
	//	report whether the power source is offloadable.
	Offloadable *bool `json:"offloadable,omitempty" url:"offloadable,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (p *PowerSource) GetPowerStatus() *PowerSourcePowerStatus {
	if p == nil {
		return nil
	}
	return p.PowerStatus
}

func (p *PowerSource) GetPowerType() *PowerSourcePowerType {
	if p == nil {
		return nil
	}
	return p.PowerType
}

func (p *PowerSource) GetPowerLevel() *PowerLevel {
	if p == nil {
		return nil
	}
	return p.PowerLevel
}

func (p *PowerSource) GetMessages() []string {
	if p == nil {
		return nil
	}
	return p.Messages
}

func (p *PowerSource) GetOffloadable() *bool {
	if p == nil {
		return nil
	}
	return p.Offloadable
}

func (p *PowerSource) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p *PowerSource) require(field *big.Int) {
	next := new(big.Int)
	if p.explicitFields != nil {
		next.Set(p.explicitFields)
	}
	next.Or(next, field)
	p.explicitFields = next
}

// SetPowerStatus sets the PowerStatus field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PowerSource) SetPowerStatus(powerStatus *PowerSourcePowerStatus) {
	p.PowerStatus = powerStatus
	p.require(powerSourceFieldPowerStatus)
}

// SetPowerType sets the PowerType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PowerSource) SetPowerType(powerType *PowerSourcePowerType) {
	p.PowerType = powerType
	p.require(powerSourceFieldPowerType)
}

// SetPowerLevel sets the PowerLevel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PowerSource) SetPowerLevel(powerLevel *PowerLevel) {
	p.PowerLevel = powerLevel
	p.require(powerSourceFieldPowerLevel)
}

// SetMessages sets the Messages field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PowerSource) SetMessages(messages []string) {
	p.Messages = messages
	p.require(powerSourceFieldMessages)
}

// SetOffloadable sets the Offloadable field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PowerSource) SetOffloadable(offloadable *bool) {
	p.Offloadable = offloadable
	p.require(powerSourceFieldOffloadable)
}

func (p *PowerSource) UnmarshalJSON(data []byte) error {
	type unmarshaler PowerSource
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*p = PowerSource(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *p)
	if err != nil {
		return err
	}
	p.extraProperties = extraProperties
	p.rawJSON = json.RawMessage(data)
	return nil
}

func (p *PowerSource) MarshalJSON() ([]byte, error) {
	type embed PowerSource
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, p.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (p *PowerSource) String() string {
	if p == nil {
		return "<nil>"
	}
	if len(p.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(p.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(p); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", p)
}

// Status of the power source.
type PowerSourcePowerStatus string

const (
	PowerSourcePowerStatusPowerStatusInvalid    PowerSourcePowerStatus = "POWER_STATUS_INVALID"
	PowerSourcePowerStatusPowerStatusUnknown    PowerSourcePowerStatus = "POWER_STATUS_UNKNOWN"
	PowerSourcePowerStatusPowerStatusNotPresent PowerSourcePowerStatus = "POWER_STATUS_NOT_PRESENT"
	PowerSourcePowerStatusPowerStatusOperating  PowerSourcePowerStatus = "POWER_STATUS_OPERATING"
	PowerSourcePowerStatusPowerStatusDisabled   PowerSourcePowerStatus = "POWER_STATUS_DISABLED"
	PowerSourcePowerStatusPowerStatusError      PowerSourcePowerStatus = "POWER_STATUS_ERROR"
)

func NewPowerSourcePowerStatusFromString(s string) (PowerSourcePowerStatus, error) {
	switch s {
	case "POWER_STATUS_INVALID":
		return PowerSourcePowerStatusPowerStatusInvalid, nil
	case "POWER_STATUS_UNKNOWN":
		return PowerSourcePowerStatusPowerStatusUnknown, nil
	case "POWER_STATUS_NOT_PRESENT":
		return PowerSourcePowerStatusPowerStatusNotPresent, nil
	case "POWER_STATUS_OPERATING":
		return PowerSourcePowerStatusPowerStatusOperating, nil
	case "POWER_STATUS_DISABLED":
		return PowerSourcePowerStatusPowerStatusDisabled, nil
	case "POWER_STATUS_ERROR":
		return PowerSourcePowerStatusPowerStatusError, nil
	}
	var t PowerSourcePowerStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (p PowerSourcePowerStatus) Ptr() *PowerSourcePowerStatus {
	return &p
}

// Used to determine the type of power source.
type PowerSourcePowerType string

const (
	PowerSourcePowerTypePowerTypeInvalid PowerSourcePowerType = "POWER_TYPE_INVALID"
	PowerSourcePowerTypePowerTypeUnknown PowerSourcePowerType = "POWER_TYPE_UNKNOWN"
	PowerSourcePowerTypePowerTypeGas     PowerSourcePowerType = "POWER_TYPE_GAS"
	PowerSourcePowerTypePowerTypeBattery PowerSourcePowerType = "POWER_TYPE_BATTERY"
)

func NewPowerSourcePowerTypeFromString(s string) (PowerSourcePowerType, error) {
	switch s {
	case "POWER_TYPE_INVALID":
		return PowerSourcePowerTypePowerTypeInvalid, nil
	case "POWER_TYPE_UNKNOWN":
		return PowerSourcePowerTypePowerTypeUnknown, nil
	case "POWER_TYPE_GAS":
		return PowerSourcePowerTypePowerTypeGas, nil
	case "POWER_TYPE_BATTERY":
		return PowerSourcePowerTypePowerTypeBattery, nil
	}
	var t PowerSourcePowerType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (p PowerSourcePowerType) Ptr() *PowerSourcePowerType {
	return &p
}

var (
	powerStateFieldSourceIDToState = big.NewInt(1 << 0)
)

// Represents the state of power sources connected to this entity.
type PowerState struct {
	// This is a map where the key is a unique id of the power source and the value is additional information about the
	//
	//	power source.
	SourceIDToState map[string]*PowerSource `json:"sourceIdToState,omitempty" url:"sourceIdToState,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (p *PowerState) GetSourceIDToState() map[string]*PowerSource {
	if p == nil {
		return nil
	}
	return p.SourceIDToState
}

func (p *PowerState) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p *PowerState) require(field *big.Int) {
	next := new(big.Int)
	if p.explicitFields != nil {
		next.Set(p.explicitFields)
	}
	next.Or(next, field)
	p.explicitFields = next
}

// SetSourceIDToState sets the SourceIDToState field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PowerState) SetSourceIDToState(sourceIDToState map[string]*PowerSource) {
	p.SourceIDToState = sourceIDToState
	p.require(powerStateFieldSourceIDToState)
}

func (p *PowerState) UnmarshalJSON(data []byte) error {
	type unmarshaler PowerState
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*p = PowerState(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *p)
	if err != nil {
		return err
	}
	p.extraProperties = extraProperties
	p.rawJSON = json.RawMessage(data)
	return nil
}

func (p *PowerState) MarshalJSON() ([]byte, error) {
	type embed PowerState
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, p.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (p *PowerState) String() string {
	if p == nil {
		return "<nil>"
	}
	if len(p.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(p.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(p); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", p)
}

var (
	primaryCorrelationFieldSecondaryEntityIDs = big.NewInt(1 << 0)
)

type PrimaryCorrelation struct {
	// The secondary entity IDs part of this correlation.
	SecondaryEntityIDs []string `json:"secondaryEntityIds,omitempty" url:"secondaryEntityIds,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (p *PrimaryCorrelation) GetSecondaryEntityIDs() []string {
	if p == nil {
		return nil
	}
	return p.SecondaryEntityIDs
}

func (p *PrimaryCorrelation) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p *PrimaryCorrelation) require(field *big.Int) {
	next := new(big.Int)
	if p.explicitFields != nil {
		next.Set(p.explicitFields)
	}
	next.Or(next, field)
	p.explicitFields = next
}

// SetSecondaryEntityIDs sets the SecondaryEntityIDs field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PrimaryCorrelation) SetSecondaryEntityIDs(secondaryEntityIDs []string) {
	p.SecondaryEntityIDs = secondaryEntityIDs
	p.require(primaryCorrelationFieldSecondaryEntityIDs)
}

func (p *PrimaryCorrelation) UnmarshalJSON(data []byte) error {
	type unmarshaler PrimaryCorrelation
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*p = PrimaryCorrelation(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *p)
	if err != nil {
		return err
	}
	p.extraProperties = extraProperties
	p.rawJSON = json.RawMessage(data)
	return nil
}

func (p *PrimaryCorrelation) MarshalJSON() ([]byte, error) {
	type embed PrimaryCorrelation
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, p.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (p *PrimaryCorrelation) String() string {
	if p == nil {
		return "<nil>"
	}
	if len(p.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(p.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(p); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", p)
}

type PrimaryMembership struct {

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (p *PrimaryMembership) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p *PrimaryMembership) require(field *big.Int) {
	next := new(big.Int)
	if p.explicitFields != nil {
		next.Set(p.explicitFields)
	}
	next.Or(next, field)
	p.explicitFields = next
}

func (p *PrimaryMembership) UnmarshalJSON(data []byte) error {
	type unmarshaler PrimaryMembership
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*p = PrimaryMembership(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *p)
	if err != nil {
		return err
	}
	p.extraProperties = extraProperties
	p.rawJSON = json.RawMessage(data)
	return nil
}

func (p *PrimaryMembership) MarshalJSON() ([]byte, error) {
	type embed PrimaryMembership
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, p.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (p *PrimaryMembership) String() string {
	if p == nil {
		return "<nil>"
	}
	if len(p.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(p.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(p); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", p)
}

var (
	projectedFrustumFieldUpperLeft   = big.NewInt(1 << 0)
	projectedFrustumFieldUpperRight  = big.NewInt(1 << 1)
	projectedFrustumFieldBottomRight = big.NewInt(1 << 2)
	projectedFrustumFieldBottomLeft  = big.NewInt(1 << 3)
)

// Represents a frustum in which which all four corner points project onto the ground. All points in this message
//
//	are optional, if the projection to the ground fails then they will not be populated.
type ProjectedFrustum struct {
	// Upper left point of the frustum.
	UpperLeft *Position `json:"upperLeft,omitempty" url:"upperLeft,omitempty"`
	// Upper right point of the frustum.
	UpperRight *Position `json:"upperRight,omitempty" url:"upperRight,omitempty"`
	// Bottom right point of the frustum.
	BottomRight *Position `json:"bottomRight,omitempty" url:"bottomRight,omitempty"`
	// Bottom left point of the frustum.
	BottomLeft *Position `json:"bottomLeft,omitempty" url:"bottomLeft,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (p *ProjectedFrustum) GetUpperLeft() *Position {
	if p == nil {
		return nil
	}
	return p.UpperLeft
}

func (p *ProjectedFrustum) GetUpperRight() *Position {
	if p == nil {
		return nil
	}
	return p.UpperRight
}

func (p *ProjectedFrustum) GetBottomRight() *Position {
	if p == nil {
		return nil
	}
	return p.BottomRight
}

func (p *ProjectedFrustum) GetBottomLeft() *Position {
	if p == nil {
		return nil
	}
	return p.BottomLeft
}

func (p *ProjectedFrustum) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p *ProjectedFrustum) require(field *big.Int) {
	next := new(big.Int)
	if p.explicitFields != nil {
		next.Set(p.explicitFields)
	}
	next.Or(next, field)
	p.explicitFields = next
}

// SetUpperLeft sets the UpperLeft field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *ProjectedFrustum) SetUpperLeft(upperLeft *Position) {
	p.UpperLeft = upperLeft
	p.require(projectedFrustumFieldUpperLeft)
}

// SetUpperRight sets the UpperRight field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *ProjectedFrustum) SetUpperRight(upperRight *Position) {
	p.UpperRight = upperRight
	p.require(projectedFrustumFieldUpperRight)
}

// SetBottomRight sets the BottomRight field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *ProjectedFrustum) SetBottomRight(bottomRight *Position) {
	p.BottomRight = bottomRight
	p.require(projectedFrustumFieldBottomRight)
}

// SetBottomLeft sets the BottomLeft field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *ProjectedFrustum) SetBottomLeft(bottomLeft *Position) {
	p.BottomLeft = bottomLeft
	p.require(projectedFrustumFieldBottomLeft)
}

func (p *ProjectedFrustum) UnmarshalJSON(data []byte) error {
	type unmarshaler ProjectedFrustum
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*p = ProjectedFrustum(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *p)
	if err != nil {
		return err
	}
	p.extraProperties = extraProperties
	p.rawJSON = json.RawMessage(data)
	return nil
}

func (p *ProjectedFrustum) MarshalJSON() ([]byte, error) {
	type embed ProjectedFrustum
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, p.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (p *ProjectedFrustum) String() string {
	if p == nil {
		return "<nil>"
	}
	if len(p.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(p.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(p); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", p)
}

var (
	provenanceFieldIntegrationName   = big.NewInt(1 << 0)
	provenanceFieldDataType          = big.NewInt(1 << 1)
	provenanceFieldSourceID          = big.NewInt(1 << 2)
	provenanceFieldSourceUpdateTime  = big.NewInt(1 << 3)
	provenanceFieldSourceDescription = big.NewInt(1 << 4)
)

// Data provenance.
type Provenance struct {
	// Name of the integration that produced this entity
	IntegrationName *string `json:"integrationName,omitempty" url:"integrationName,omitempty"`
	// Source data type of this entity. Examples: ADSB, Link16, etc.
	DataType *string `json:"dataType,omitempty" url:"dataType,omitempty"`
	// An ID that allows an element from a source to be uniquely identified
	SourceID *string `json:"sourceId,omitempty" url:"sourceId,omitempty"`
	// The time, according to the source system, that the data in the entity was last modified. Generally, this should
	//
	//	be the time that the source-reported time of validity of the data in the entity. This field must be
	//	updated with every change to the entity or else Entity Manager will discard the update.
	SourceUpdateTime *time.Time `json:"sourceUpdateTime,omitempty" url:"sourceUpdateTime,omitempty"`
	// Description of the modification source. In the case of a user this is the email address.
	SourceDescription *string `json:"sourceDescription,omitempty" url:"sourceDescription,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (p *Provenance) GetIntegrationName() *string {
	if p == nil {
		return nil
	}
	return p.IntegrationName
}

func (p *Provenance) GetDataType() *string {
	if p == nil {
		return nil
	}
	return p.DataType
}

func (p *Provenance) GetSourceID() *string {
	if p == nil {
		return nil
	}
	return p.SourceID
}

func (p *Provenance) GetSourceUpdateTime() *time.Time {
	if p == nil {
		return nil
	}
	return p.SourceUpdateTime
}

func (p *Provenance) GetSourceDescription() *string {
	if p == nil {
		return nil
	}
	return p.SourceDescription
}

func (p *Provenance) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p *Provenance) require(field *big.Int) {
	next := new(big.Int)
	if p.explicitFields != nil {
		next.Set(p.explicitFields)
	}
	next.Or(next, field)
	p.explicitFields = next
}

// SetIntegrationName sets the IntegrationName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *Provenance) SetIntegrationName(integrationName *string) {
	p.IntegrationName = integrationName
	p.require(provenanceFieldIntegrationName)
}

// SetDataType sets the DataType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *Provenance) SetDataType(dataType *string) {
	p.DataType = dataType
	p.require(provenanceFieldDataType)
}

// SetSourceID sets the SourceID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *Provenance) SetSourceID(sourceID *string) {
	p.SourceID = sourceID
	p.require(provenanceFieldSourceID)
}

// SetSourceUpdateTime sets the SourceUpdateTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *Provenance) SetSourceUpdateTime(sourceUpdateTime *time.Time) {
	p.SourceUpdateTime = sourceUpdateTime
	p.require(provenanceFieldSourceUpdateTime)
}

// SetSourceDescription sets the SourceDescription field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *Provenance) SetSourceDescription(sourceDescription *string) {
	p.SourceDescription = sourceDescription
	p.require(provenanceFieldSourceDescription)
}

func (p *Provenance) UnmarshalJSON(data []byte) error {
	type embed Provenance
	var unmarshaler = struct {
		embed
		SourceUpdateTime *internal.DateTime `json:"sourceUpdateTime,omitempty"`
	}{
		embed: embed(*p),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*p = Provenance(unmarshaler.embed)
	p.SourceUpdateTime = unmarshaler.SourceUpdateTime.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *p)
	if err != nil {
		return err
	}
	p.extraProperties = extraProperties
	p.rawJSON = json.RawMessage(data)
	return nil
}

func (p *Provenance) MarshalJSON() ([]byte, error) {
	type embed Provenance
	var marshaler = struct {
		embed
		SourceUpdateTime *internal.DateTime `json:"sourceUpdateTime,omitempty"`
	}{
		embed:            embed(*p),
		SourceUpdateTime: internal.NewOptionalDateTime(p.SourceUpdateTime),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, p.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (p *Provenance) String() string {
	if p == nil {
		return "<nil>"
	}
	if len(p.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(p.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(p); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", p)
}

var (
	pulseRepetitionIntervalFieldPulseRepetitionIntervalS = big.NewInt(1 << 0)
)

// A component that describe the length in time between two pulses
type PulseRepetitionInterval struct {
	PulseRepetitionIntervalS *Measurement `json:"pulseRepetitionIntervalS,omitempty" url:"pulseRepetitionIntervalS,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (p *PulseRepetitionInterval) GetPulseRepetitionIntervalS() *Measurement {
	if p == nil {
		return nil
	}
	return p.PulseRepetitionIntervalS
}

func (p *PulseRepetitionInterval) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p *PulseRepetitionInterval) require(field *big.Int) {
	next := new(big.Int)
	if p.explicitFields != nil {
		next.Set(p.explicitFields)
	}
	next.Or(next, field)
	p.explicitFields = next
}

// SetPulseRepetitionIntervalS sets the PulseRepetitionIntervalS field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PulseRepetitionInterval) SetPulseRepetitionIntervalS(pulseRepetitionIntervalS *Measurement) {
	p.PulseRepetitionIntervalS = pulseRepetitionIntervalS
	p.require(pulseRepetitionIntervalFieldPulseRepetitionIntervalS)
}

func (p *PulseRepetitionInterval) UnmarshalJSON(data []byte) error {
	type unmarshaler PulseRepetitionInterval
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*p = PulseRepetitionInterval(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *p)
	if err != nil {
		return err
	}
	p.extraProperties = extraProperties
	p.rawJSON = json.RawMessage(data)
	return nil
}

func (p *PulseRepetitionInterval) MarshalJSON() ([]byte, error) {
	type embed PulseRepetitionInterval
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, p.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (p *PulseRepetitionInterval) String() string {
	if p == nil {
		return "<nil>"
	}
	if len(p.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(p.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(p); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", p)
}

var (
	quaternionFieldX = big.NewInt(1 << 0)
	quaternionFieldY = big.NewInt(1 << 1)
	quaternionFieldZ = big.NewInt(1 << 2)
	quaternionFieldW = big.NewInt(1 << 3)
)

type Quaternion struct {
	// x, y, z are vector portion, w is scalar
	X *float64 `json:"x,omitempty" url:"x,omitempty"`
	Y *float64 `json:"y,omitempty" url:"y,omitempty"`
	Z *float64 `json:"z,omitempty" url:"z,omitempty"`
	W *float64 `json:"w,omitempty" url:"w,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (q *Quaternion) GetX() *float64 {
	if q == nil {
		return nil
	}
	return q.X
}

func (q *Quaternion) GetY() *float64 {
	if q == nil {
		return nil
	}
	return q.Y
}

func (q *Quaternion) GetZ() *float64 {
	if q == nil {
		return nil
	}
	return q.Z
}

func (q *Quaternion) GetW() *float64 {
	if q == nil {
		return nil
	}
	return q.W
}

func (q *Quaternion) GetExtraProperties() map[string]interface{} {
	if q == nil {
		return nil
	}
	return q.extraProperties
}

func (q *Quaternion) require(field *big.Int) {
	next := new(big.Int)
	if q.explicitFields != nil {
		next.Set(q.explicitFields)
	}
	next.Or(next, field)
	q.explicitFields = next
}

// SetX sets the X field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (q *Quaternion) SetX(x *float64) {
	q.X = x
	q.require(quaternionFieldX)
}

// SetY sets the Y field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (q *Quaternion) SetY(y *float64) {
	q.Y = y
	q.require(quaternionFieldY)
}

// SetZ sets the Z field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (q *Quaternion) SetZ(z *float64) {
	q.Z = z
	q.require(quaternionFieldZ)
}

// SetW sets the W field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (q *Quaternion) SetW(w *float64) {
	q.W = w
	q.require(quaternionFieldW)
}

func (q *Quaternion) UnmarshalJSON(data []byte) error {
	type unmarshaler Quaternion
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*q = Quaternion(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *q)
	if err != nil {
		return err
	}
	q.extraProperties = extraProperties
	q.rawJSON = json.RawMessage(data)
	return nil
}

func (q *Quaternion) MarshalJSON() ([]byte, error) {
	type embed Quaternion
	var marshaler = struct {
		embed
	}{
		embed: embed(*q),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, q.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (q *Quaternion) String() string {
	if q == nil {
		return "<nil>"
	}
	if len(q.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(q.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(q); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", q)
}

var (
	rangeRingsFieldMinDistanceM  = big.NewInt(1 << 0)
	rangeRingsFieldMaxDistanceM  = big.NewInt(1 << 1)
	rangeRingsFieldRingCount     = big.NewInt(1 << 2)
	rangeRingsFieldRingLineColor = big.NewInt(1 << 3)
)

// Range rings allow visual assessment of map distance at varying zoom levels.
type RangeRings struct {
	// The minimum range ring distance, specified in meters.
	MinDistanceM *float64 `json:"minDistanceM,omitempty" url:"minDistanceM,omitempty"`
	// The maximum range ring distance, specified in meters.
	MaxDistanceM *float64 `json:"maxDistanceM,omitempty" url:"maxDistanceM,omitempty"`
	// The count of range rings.
	RingCount *int `json:"ringCount,omitempty" url:"ringCount,omitempty"`
	// The color of range rings, specified in hex string.
	RingLineColor *Color `json:"ringLineColor,omitempty" url:"ringLineColor,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (r *RangeRings) GetMinDistanceM() *float64 {
	if r == nil {
		return nil
	}
	return r.MinDistanceM
}

func (r *RangeRings) GetMaxDistanceM() *float64 {
	if r == nil {
		return nil
	}
	return r.MaxDistanceM
}

func (r *RangeRings) GetRingCount() *int {
	if r == nil {
		return nil
	}
	return r.RingCount
}

func (r *RangeRings) GetRingLineColor() *Color {
	if r == nil {
		return nil
	}
	return r.RingLineColor
}

func (r *RangeRings) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r *RangeRings) require(field *big.Int) {
	next := new(big.Int)
	if r.explicitFields != nil {
		next.Set(r.explicitFields)
	}
	next.Or(next, field)
	r.explicitFields = next
}

// SetMinDistanceM sets the MinDistanceM field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (r *RangeRings) SetMinDistanceM(minDistanceM *float64) {
	r.MinDistanceM = minDistanceM
	r.require(rangeRingsFieldMinDistanceM)
}

// SetMaxDistanceM sets the MaxDistanceM field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (r *RangeRings) SetMaxDistanceM(maxDistanceM *float64) {
	r.MaxDistanceM = maxDistanceM
	r.require(rangeRingsFieldMaxDistanceM)
}

// SetRingCount sets the RingCount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (r *RangeRings) SetRingCount(ringCount *int) {
	r.RingCount = ringCount
	r.require(rangeRingsFieldRingCount)
}

// SetRingLineColor sets the RingLineColor field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (r *RangeRings) SetRingLineColor(ringLineColor *Color) {
	r.RingLineColor = ringLineColor
	r.require(rangeRingsFieldRingLineColor)
}

func (r *RangeRings) UnmarshalJSON(data []byte) error {
	type unmarshaler RangeRings
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*r = RangeRings(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	r.rawJSON = json.RawMessage(data)
	return nil
}

func (r *RangeRings) MarshalJSON() ([]byte, error) {
	type embed RangeRings
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, r.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (r *RangeRings) String() string {
	if r == nil {
		return "<nil>"
	}
	if len(r.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(r.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(r); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", r)
}

var (
	relationshipFieldRelatedEntityID  = big.NewInt(1 << 0)
	relationshipFieldRelationshipID   = big.NewInt(1 << 1)
	relationshipFieldRelationshipType = big.NewInt(1 << 2)
)

// The relationship component indicates a relationship to another entity.
type Relationship struct {
	// The entity ID to which this entity is related.
	RelatedEntityID *string `json:"relatedEntityId,omitempty" url:"relatedEntityId,omitempty"`
	// A unique identifier for this relationship. Allows removing or updating relationships.
	RelationshipID *string `json:"relationshipId,omitempty" url:"relationshipId,omitempty"`
	// The relationship type
	RelationshipType *RelationshipType `json:"relationshipType,omitempty" url:"relationshipType,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (r *Relationship) GetRelatedEntityID() *string {
	if r == nil {
		return nil
	}
	return r.RelatedEntityID
}

func (r *Relationship) GetRelationshipID() *string {
	if r == nil {
		return nil
	}
	return r.RelationshipID
}

func (r *Relationship) GetRelationshipType() *RelationshipType {
	if r == nil {
		return nil
	}
	return r.RelationshipType
}

func (r *Relationship) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r *Relationship) require(field *big.Int) {
	next := new(big.Int)
	if r.explicitFields != nil {
		next.Set(r.explicitFields)
	}
	next.Or(next, field)
	r.explicitFields = next
}

// SetRelatedEntityID sets the RelatedEntityID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (r *Relationship) SetRelatedEntityID(relatedEntityID *string) {
	r.RelatedEntityID = relatedEntityID
	r.require(relationshipFieldRelatedEntityID)
}

// SetRelationshipID sets the RelationshipID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (r *Relationship) SetRelationshipID(relationshipID *string) {
	r.RelationshipID = relationshipID
	r.require(relationshipFieldRelationshipID)
}

// SetRelationshipType sets the RelationshipType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (r *Relationship) SetRelationshipType(relationshipType *RelationshipType) {
	r.RelationshipType = relationshipType
	r.require(relationshipFieldRelationshipType)
}

func (r *Relationship) UnmarshalJSON(data []byte) error {
	type unmarshaler Relationship
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*r = Relationship(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	r.rawJSON = json.RawMessage(data)
	return nil
}

func (r *Relationship) MarshalJSON() ([]byte, error) {
	type embed Relationship
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, r.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (r *Relationship) String() string {
	if r == nil {
		return "<nil>"
	}
	if len(r.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(r.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(r); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", r)
}

var (
	relationshipTypeFieldTrackedBy    = big.NewInt(1 << 0)
	relationshipTypeFieldGroupChild   = big.NewInt(1 << 1)
	relationshipTypeFieldGroupParent  = big.NewInt(1 << 2)
	relationshipTypeFieldMergedFrom   = big.NewInt(1 << 3)
	relationshipTypeFieldActiveTarget = big.NewInt(1 << 4)
)

// Determines the type of relationship between this entity and another.
type RelationshipType struct {
	TrackedBy    *TrackedBy    `json:"trackedBy,omitempty" url:"trackedBy,omitempty"`
	GroupChild   *GroupChild   `json:"groupChild,omitempty" url:"groupChild,omitempty"`
	GroupParent  *GroupParent  `json:"groupParent,omitempty" url:"groupParent,omitempty"`
	MergedFrom   *MergedFrom   `json:"mergedFrom,omitempty" url:"mergedFrom,omitempty"`
	ActiveTarget *ActiveTarget `json:"activeTarget,omitempty" url:"activeTarget,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (r *RelationshipType) GetTrackedBy() *TrackedBy {
	if r == nil {
		return nil
	}
	return r.TrackedBy
}

func (r *RelationshipType) GetGroupChild() *GroupChild {
	if r == nil {
		return nil
	}
	return r.GroupChild
}

func (r *RelationshipType) GetGroupParent() *GroupParent {
	if r == nil {
		return nil
	}
	return r.GroupParent
}

func (r *RelationshipType) GetMergedFrom() *MergedFrom {
	if r == nil {
		return nil
	}
	return r.MergedFrom
}

func (r *RelationshipType) GetActiveTarget() *ActiveTarget {
	if r == nil {
		return nil
	}
	return r.ActiveTarget
}

func (r *RelationshipType) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r *RelationshipType) require(field *big.Int) {
	next := new(big.Int)
	if r.explicitFields != nil {
		next.Set(r.explicitFields)
	}
	next.Or(next, field)
	r.explicitFields = next
}

// SetTrackedBy sets the TrackedBy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (r *RelationshipType) SetTrackedBy(trackedBy *TrackedBy) {
	r.TrackedBy = trackedBy
	r.require(relationshipTypeFieldTrackedBy)
}

// SetGroupChild sets the GroupChild field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (r *RelationshipType) SetGroupChild(groupChild *GroupChild) {
	r.GroupChild = groupChild
	r.require(relationshipTypeFieldGroupChild)
}

// SetGroupParent sets the GroupParent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (r *RelationshipType) SetGroupParent(groupParent *GroupParent) {
	r.GroupParent = groupParent
	r.require(relationshipTypeFieldGroupParent)
}

// SetMergedFrom sets the MergedFrom field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (r *RelationshipType) SetMergedFrom(mergedFrom *MergedFrom) {
	r.MergedFrom = mergedFrom
	r.require(relationshipTypeFieldMergedFrom)
}

// SetActiveTarget sets the ActiveTarget field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (r *RelationshipType) SetActiveTarget(activeTarget *ActiveTarget) {
	r.ActiveTarget = activeTarget
	r.require(relationshipTypeFieldActiveTarget)
}

func (r *RelationshipType) UnmarshalJSON(data []byte) error {
	type unmarshaler RelationshipType
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*r = RelationshipType(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	r.rawJSON = json.RawMessage(data)
	return nil
}

func (r *RelationshipType) MarshalJSON() ([]byte, error) {
	type embed RelationshipType
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, r.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (r *RelationshipType) String() string {
	if r == nil {
		return "<nil>"
	}
	if len(r.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(r.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(r); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", r)
}

var (
	relationshipsFieldRelationships = big.NewInt(1 << 0)
)

// The relationships between this entity and other entities in the common operational picture.
type Relationships struct {
	Relationships []*Relationship `json:"relationships,omitempty" url:"relationships,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (r *Relationships) GetRelationships() []*Relationship {
	if r == nil {
		return nil
	}
	return r.Relationships
}

func (r *Relationships) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r *Relationships) require(field *big.Int) {
	next := new(big.Int)
	if r.explicitFields != nil {
		next.Set(r.explicitFields)
	}
	next.Or(next, field)
	r.explicitFields = next
}

// SetRelationships sets the Relationships field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (r *Relationships) SetRelationships(relationships []*Relationship) {
	r.Relationships = relationships
	r.require(relationshipsFieldRelationships)
}

func (r *Relationships) UnmarshalJSON(data []byte) error {
	type unmarshaler Relationships
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*r = Relationships(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	r.rawJSON = json.RawMessage(data)
	return nil
}

func (r *Relationships) MarshalJSON() ([]byte, error) {
	type embed Relationships
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, r.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (r *Relationships) String() string {
	if r == nil {
		return "<nil>"
	}
	if len(r.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(r.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(r); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", r)
}

var (
	rfConfigurationFieldFrequencyRangeHz = big.NewInt(1 << 0)
	rfConfigurationFieldBandwidthRangeHz = big.NewInt(1 << 1)
)

// Represents RF configurations supported on this sensor.
type RfConfiguration struct {
	// Frequency ranges that are available for this sensor.
	FrequencyRangeHz []*FrequencyRange `json:"frequencyRangeHz,omitempty" url:"frequencyRangeHz,omitempty"`
	// Bandwidth ranges that are available for this sensor.
	BandwidthRangeHz []*BandwidthRange `json:"bandwidthRangeHz,omitempty" url:"bandwidthRangeHz,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (r *RfConfiguration) GetFrequencyRangeHz() []*FrequencyRange {
	if r == nil {
		return nil
	}
	return r.FrequencyRangeHz
}

func (r *RfConfiguration) GetBandwidthRangeHz() []*BandwidthRange {
	if r == nil {
		return nil
	}
	return r.BandwidthRangeHz
}

func (r *RfConfiguration) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r *RfConfiguration) require(field *big.Int) {
	next := new(big.Int)
	if r.explicitFields != nil {
		next.Set(r.explicitFields)
	}
	next.Or(next, field)
	r.explicitFields = next
}

// SetFrequencyRangeHz sets the FrequencyRangeHz field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (r *RfConfiguration) SetFrequencyRangeHz(frequencyRangeHz []*FrequencyRange) {
	r.FrequencyRangeHz = frequencyRangeHz
	r.require(rfConfigurationFieldFrequencyRangeHz)
}

// SetBandwidthRangeHz sets the BandwidthRangeHz field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (r *RfConfiguration) SetBandwidthRangeHz(bandwidthRangeHz []*BandwidthRange) {
	r.BandwidthRangeHz = bandwidthRangeHz
	r.require(rfConfigurationFieldBandwidthRangeHz)
}

func (r *RfConfiguration) UnmarshalJSON(data []byte) error {
	type unmarshaler RfConfiguration
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*r = RfConfiguration(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	r.rawJSON = json.RawMessage(data)
	return nil
}

func (r *RfConfiguration) MarshalJSON() ([]byte, error) {
	type embed RfConfiguration
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, r.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (r *RfConfiguration) String() string {
	if r == nil {
		return "<nil>"
	}
	if len(r.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(r.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(r); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", r)
}

var (
	routeDetailsFieldDestinationName      = big.NewInt(1 << 0)
	routeDetailsFieldEstimatedArrivalTime = big.NewInt(1 << 1)
)

type RouteDetails struct {
	// Free form text giving the name of the entity's destination
	DestinationName *string `json:"destinationName,omitempty" url:"destinationName,omitempty"`
	// Estimated time of arrival at destination
	EstimatedArrivalTime *time.Time `json:"estimatedArrivalTime,omitempty" url:"estimatedArrivalTime,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (r *RouteDetails) GetDestinationName() *string {
	if r == nil {
		return nil
	}
	return r.DestinationName
}

func (r *RouteDetails) GetEstimatedArrivalTime() *time.Time {
	if r == nil {
		return nil
	}
	return r.EstimatedArrivalTime
}

func (r *RouteDetails) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r *RouteDetails) require(field *big.Int) {
	next := new(big.Int)
	if r.explicitFields != nil {
		next.Set(r.explicitFields)
	}
	next.Or(next, field)
	r.explicitFields = next
}

// SetDestinationName sets the DestinationName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (r *RouteDetails) SetDestinationName(destinationName *string) {
	r.DestinationName = destinationName
	r.require(routeDetailsFieldDestinationName)
}

// SetEstimatedArrivalTime sets the EstimatedArrivalTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (r *RouteDetails) SetEstimatedArrivalTime(estimatedArrivalTime *time.Time) {
	r.EstimatedArrivalTime = estimatedArrivalTime
	r.require(routeDetailsFieldEstimatedArrivalTime)
}

func (r *RouteDetails) UnmarshalJSON(data []byte) error {
	type embed RouteDetails
	var unmarshaler = struct {
		embed
		EstimatedArrivalTime *internal.DateTime `json:"estimatedArrivalTime,omitempty"`
	}{
		embed: embed(*r),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*r = RouteDetails(unmarshaler.embed)
	r.EstimatedArrivalTime = unmarshaler.EstimatedArrivalTime.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	r.rawJSON = json.RawMessage(data)
	return nil
}

func (r *RouteDetails) MarshalJSON() ([]byte, error) {
	type embed RouteDetails
	var marshaler = struct {
		embed
		EstimatedArrivalTime *internal.DateTime `json:"estimatedArrivalTime,omitempty"`
	}{
		embed:                embed(*r),
		EstimatedArrivalTime: internal.NewOptionalDateTime(r.EstimatedArrivalTime),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, r.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (r *RouteDetails) String() string {
	if r == nil {
		return "<nil>"
	}
	if len(r.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(r.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(r); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", r)
}

var (
	scanCharacteristicsFieldScanType    = big.NewInt(1 << 0)
	scanCharacteristicsFieldScanPeriodS = big.NewInt(1 << 1)
)

// A component that describes the scanning characteristics of a signal
type ScanCharacteristics struct {
	ScanType    *ScanCharacteristicsScanType `json:"scanType,omitempty" url:"scanType,omitempty"`
	ScanPeriodS *float64                     `json:"scanPeriodS,omitempty" url:"scanPeriodS,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *ScanCharacteristics) GetScanType() *ScanCharacteristicsScanType {
	if s == nil {
		return nil
	}
	return s.ScanType
}

func (s *ScanCharacteristics) GetScanPeriodS() *float64 {
	if s == nil {
		return nil
	}
	return s.ScanPeriodS
}

func (s *ScanCharacteristics) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *ScanCharacteristics) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetScanType sets the ScanType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *ScanCharacteristics) SetScanType(scanType *ScanCharacteristicsScanType) {
	s.ScanType = scanType
	s.require(scanCharacteristicsFieldScanType)
}

// SetScanPeriodS sets the ScanPeriodS field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *ScanCharacteristics) SetScanPeriodS(scanPeriodS *float64) {
	s.ScanPeriodS = scanPeriodS
	s.require(scanCharacteristicsFieldScanPeriodS)
}

func (s *ScanCharacteristics) UnmarshalJSON(data []byte) error {
	type unmarshaler ScanCharacteristics
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = ScanCharacteristics(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *ScanCharacteristics) MarshalJSON() ([]byte, error) {
	type embed ScanCharacteristics
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *ScanCharacteristics) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

type ScanCharacteristicsScanType string

const (
	ScanCharacteristicsScanTypeScanTypeInvalid                        ScanCharacteristicsScanType = "SCAN_TYPE_INVALID"
	ScanCharacteristicsScanTypeScanTypeCircular                       ScanCharacteristicsScanType = "SCAN_TYPE_CIRCULAR"
	ScanCharacteristicsScanTypeScanTypeBidirectionalHorizontalSector  ScanCharacteristicsScanType = "SCAN_TYPE_BIDIRECTIONAL_HORIZONTAL_SECTOR"
	ScanCharacteristicsScanTypeScanTypeBidirectionalVerticalSector    ScanCharacteristicsScanType = "SCAN_TYPE_BIDIRECTIONAL_VERTICAL_SECTOR"
	ScanCharacteristicsScanTypeScanTypeNonScanning                    ScanCharacteristicsScanType = "SCAN_TYPE_NON_SCANNING"
	ScanCharacteristicsScanTypeScanTypeIrregular                      ScanCharacteristicsScanType = "SCAN_TYPE_IRREGULAR"
	ScanCharacteristicsScanTypeScanTypeConical                        ScanCharacteristicsScanType = "SCAN_TYPE_CONICAL"
	ScanCharacteristicsScanTypeScanTypeLobeSwitching                  ScanCharacteristicsScanType = "SCAN_TYPE_LOBE_SWITCHING"
	ScanCharacteristicsScanTypeScanTypeRaster                         ScanCharacteristicsScanType = "SCAN_TYPE_RASTER"
	ScanCharacteristicsScanTypeScanTypeCircularVerticalSector         ScanCharacteristicsScanType = "SCAN_TYPE_CIRCULAR_VERTICAL_SECTOR"
	ScanCharacteristicsScanTypeScanTypeCircularConical                ScanCharacteristicsScanType = "SCAN_TYPE_CIRCULAR_CONICAL"
	ScanCharacteristicsScanTypeScanTypeSectorConical                  ScanCharacteristicsScanType = "SCAN_TYPE_SECTOR_CONICAL"
	ScanCharacteristicsScanTypeScanTypeAgileBeam                      ScanCharacteristicsScanType = "SCAN_TYPE_AGILE_BEAM"
	ScanCharacteristicsScanTypeScanTypeUnidirectionalVerticalSector   ScanCharacteristicsScanType = "SCAN_TYPE_UNIDIRECTIONAL_VERTICAL_SECTOR"
	ScanCharacteristicsScanTypeScanTypeUnidirectionalHorizontalSector ScanCharacteristicsScanType = "SCAN_TYPE_UNIDIRECTIONAL_HORIZONTAL_SECTOR"
	ScanCharacteristicsScanTypeScanTypeUnidirectionalSector           ScanCharacteristicsScanType = "SCAN_TYPE_UNIDIRECTIONAL_SECTOR"
	ScanCharacteristicsScanTypeScanTypeBidirectionalSector            ScanCharacteristicsScanType = "SCAN_TYPE_BIDIRECTIONAL_SECTOR"
)

func NewScanCharacteristicsScanTypeFromString(s string) (ScanCharacteristicsScanType, error) {
	switch s {
	case "SCAN_TYPE_INVALID":
		return ScanCharacteristicsScanTypeScanTypeInvalid, nil
	case "SCAN_TYPE_CIRCULAR":
		return ScanCharacteristicsScanTypeScanTypeCircular, nil
	case "SCAN_TYPE_BIDIRECTIONAL_HORIZONTAL_SECTOR":
		return ScanCharacteristicsScanTypeScanTypeBidirectionalHorizontalSector, nil
	case "SCAN_TYPE_BIDIRECTIONAL_VERTICAL_SECTOR":
		return ScanCharacteristicsScanTypeScanTypeBidirectionalVerticalSector, nil
	case "SCAN_TYPE_NON_SCANNING":
		return ScanCharacteristicsScanTypeScanTypeNonScanning, nil
	case "SCAN_TYPE_IRREGULAR":
		return ScanCharacteristicsScanTypeScanTypeIrregular, nil
	case "SCAN_TYPE_CONICAL":
		return ScanCharacteristicsScanTypeScanTypeConical, nil
	case "SCAN_TYPE_LOBE_SWITCHING":
		return ScanCharacteristicsScanTypeScanTypeLobeSwitching, nil
	case "SCAN_TYPE_RASTER":
		return ScanCharacteristicsScanTypeScanTypeRaster, nil
	case "SCAN_TYPE_CIRCULAR_VERTICAL_SECTOR":
		return ScanCharacteristicsScanTypeScanTypeCircularVerticalSector, nil
	case "SCAN_TYPE_CIRCULAR_CONICAL":
		return ScanCharacteristicsScanTypeScanTypeCircularConical, nil
	case "SCAN_TYPE_SECTOR_CONICAL":
		return ScanCharacteristicsScanTypeScanTypeSectorConical, nil
	case "SCAN_TYPE_AGILE_BEAM":
		return ScanCharacteristicsScanTypeScanTypeAgileBeam, nil
	case "SCAN_TYPE_UNIDIRECTIONAL_VERTICAL_SECTOR":
		return ScanCharacteristicsScanTypeScanTypeUnidirectionalVerticalSector, nil
	case "SCAN_TYPE_UNIDIRECTIONAL_HORIZONTAL_SECTOR":
		return ScanCharacteristicsScanTypeScanTypeUnidirectionalHorizontalSector, nil
	case "SCAN_TYPE_UNIDIRECTIONAL_SECTOR":
		return ScanCharacteristicsScanTypeScanTypeUnidirectionalSector, nil
	case "SCAN_TYPE_BIDIRECTIONAL_SECTOR":
		return ScanCharacteristicsScanTypeScanTypeBidirectionalSector, nil
	}
	var t ScanCharacteristicsScanType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s ScanCharacteristicsScanType) Ptr() *ScanCharacteristicsScanType {
	return &s
}

var (
	scheduleFieldWindows      = big.NewInt(1 << 0)
	scheduleFieldScheduleID   = big.NewInt(1 << 1)
	scheduleFieldScheduleType = big.NewInt(1 << 2)
)

// A Schedule associated with this entity
type Schedule struct {
	// expression that represents this schedule's "ON" state
	Windows []*CronWindow `json:"windows,omitempty" url:"windows,omitempty"`
	// A unique identifier for this schedule.
	ScheduleID *string `json:"scheduleId,omitempty" url:"scheduleId,omitempty"`
	// The schedule type
	ScheduleType *ScheduleScheduleType `json:"scheduleType,omitempty" url:"scheduleType,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *Schedule) GetWindows() []*CronWindow {
	if s == nil {
		return nil
	}
	return s.Windows
}

func (s *Schedule) GetScheduleID() *string {
	if s == nil {
		return nil
	}
	return s.ScheduleID
}

func (s *Schedule) GetScheduleType() *ScheduleScheduleType {
	if s == nil {
		return nil
	}
	return s.ScheduleType
}

func (s *Schedule) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *Schedule) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetWindows sets the Windows field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Schedule) SetWindows(windows []*CronWindow) {
	s.Windows = windows
	s.require(scheduleFieldWindows)
}

// SetScheduleID sets the ScheduleID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Schedule) SetScheduleID(scheduleID *string) {
	s.ScheduleID = scheduleID
	s.require(scheduleFieldScheduleID)
}

// SetScheduleType sets the ScheduleType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Schedule) SetScheduleType(scheduleType *ScheduleScheduleType) {
	s.ScheduleType = scheduleType
	s.require(scheduleFieldScheduleType)
}

func (s *Schedule) UnmarshalJSON(data []byte) error {
	type unmarshaler Schedule
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = Schedule(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *Schedule) MarshalJSON() ([]byte, error) {
	type embed Schedule
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *Schedule) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

// The schedule type
type ScheduleScheduleType string

const (
	ScheduleScheduleTypeScheduleTypeInvalid         ScheduleScheduleType = "SCHEDULE_TYPE_INVALID"
	ScheduleScheduleTypeScheduleTypeZoneEnabled     ScheduleScheduleType = "SCHEDULE_TYPE_ZONE_ENABLED"
	ScheduleScheduleTypeScheduleTypeZoneTempEnabled ScheduleScheduleType = "SCHEDULE_TYPE_ZONE_TEMP_ENABLED"
)

func NewScheduleScheduleTypeFromString(s string) (ScheduleScheduleType, error) {
	switch s {
	case "SCHEDULE_TYPE_INVALID":
		return ScheduleScheduleTypeScheduleTypeInvalid, nil
	case "SCHEDULE_TYPE_ZONE_ENABLED":
		return ScheduleScheduleTypeScheduleTypeZoneEnabled, nil
	case "SCHEDULE_TYPE_ZONE_TEMP_ENABLED":
		return ScheduleScheduleTypeScheduleTypeZoneTempEnabled, nil
	}
	var t ScheduleScheduleType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s ScheduleScheduleType) Ptr() *ScheduleScheduleType {
	return &s
}

var (
	schedulesFieldSchedules = big.NewInt(1 << 0)
)

// Schedules associated with this entity
type Schedules struct {
	Schedules []*Schedule `json:"schedules,omitempty" url:"schedules,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *Schedules) GetSchedules() []*Schedule {
	if s == nil {
		return nil
	}
	return s.Schedules
}

func (s *Schedules) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *Schedules) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetSchedules sets the Schedules field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Schedules) SetSchedules(schedules []*Schedule) {
	s.Schedules = schedules
	s.require(schedulesFieldSchedules)
}

func (s *Schedules) UnmarshalJSON(data []byte) error {
	type unmarshaler Schedules
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = Schedules(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *Schedules) MarshalJSON() ([]byte, error) {
	type embed Schedules
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *Schedules) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

var (
	secondaryCorrelationFieldPrimaryEntityID = big.NewInt(1 << 0)
	secondaryCorrelationFieldMetadata        = big.NewInt(1 << 1)
)

type SecondaryCorrelation struct {
	// The primary of this correlation.
	PrimaryEntityID *string `json:"primaryEntityId,omitempty" url:"primaryEntityId,omitempty"`
	// Metadata about the correlation.
	Metadata *CorrelationMetadata `json:"metadata,omitempty" url:"metadata,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SecondaryCorrelation) GetPrimaryEntityID() *string {
	if s == nil {
		return nil
	}
	return s.PrimaryEntityID
}

func (s *SecondaryCorrelation) GetMetadata() *CorrelationMetadata {
	if s == nil {
		return nil
	}
	return s.Metadata
}

func (s *SecondaryCorrelation) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SecondaryCorrelation) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetPrimaryEntityID sets the PrimaryEntityID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SecondaryCorrelation) SetPrimaryEntityID(primaryEntityID *string) {
	s.PrimaryEntityID = primaryEntityID
	s.require(secondaryCorrelationFieldPrimaryEntityID)
}

// SetMetadata sets the Metadata field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SecondaryCorrelation) SetMetadata(metadata *CorrelationMetadata) {
	s.Metadata = metadata
	s.require(secondaryCorrelationFieldMetadata)
}

func (s *SecondaryCorrelation) UnmarshalJSON(data []byte) error {
	type unmarshaler SecondaryCorrelation
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SecondaryCorrelation(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SecondaryCorrelation) MarshalJSON() ([]byte, error) {
	type embed SecondaryCorrelation
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SecondaryCorrelation) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

var (
	sensorFieldSensorID               = big.NewInt(1 << 0)
	sensorFieldOperationalState       = big.NewInt(1 << 1)
	sensorFieldSensorType             = big.NewInt(1 << 2)
	sensorFieldSensorDescription      = big.NewInt(1 << 3)
	sensorFieldRfConfiguraton         = big.NewInt(1 << 4)
	sensorFieldLastDetectionTimestamp = big.NewInt(1 << 5)
	sensorFieldFieldsOfView           = big.NewInt(1 << 6)
	sensorFieldCameraConfiguration    = big.NewInt(1 << 7)
)

// Individual sensor configuration.
type Sensor struct {
	// This generally is used to indicate a specific type at a more detailed granularity. E.g. COMInt or LWIR
	SensorID         *string                 `json:"sensorId,omitempty" url:"sensorId,omitempty"`
	OperationalState *SensorOperationalState `json:"operationalState,omitempty" url:"operationalState,omitempty"`
	// The type of sensor
	SensorType *SensorSensorType `json:"sensorType,omitempty" url:"sensorType,omitempty"`
	// A human readable description of the sensor
	SensorDescription *string `json:"sensorDescription,omitempty" url:"sensorDescription,omitempty"`
	// RF configuration details of the sensor
	RfConfiguraton *RfConfiguration `json:"rfConfiguraton,omitempty" url:"rfConfiguraton,omitempty"`
	// Time of the latest detection from the sensor
	LastDetectionTimestamp *time.Time `json:"lastDetectionTimestamp,omitempty" url:"lastDetectionTimestamp,omitempty"`
	// Multiple fields of view for a single sensor component
	FieldsOfView []*FieldOfView `json:"fieldsOfView,omitempty" url:"fieldsOfView,omitempty"`
	// Camera zoom state, for camera sensors.
	CameraConfiguration *CameraConfiguration `json:"cameraConfiguration,omitempty" url:"cameraConfiguration,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *Sensor) GetSensorID() *string {
	if s == nil {
		return nil
	}
	return s.SensorID
}

func (s *Sensor) GetOperationalState() *SensorOperationalState {
	if s == nil {
		return nil
	}
	return s.OperationalState
}

func (s *Sensor) GetSensorType() *SensorSensorType {
	if s == nil {
		return nil
	}
	return s.SensorType
}

func (s *Sensor) GetSensorDescription() *string {
	if s == nil {
		return nil
	}
	return s.SensorDescription
}

func (s *Sensor) GetRfConfiguraton() *RfConfiguration {
	if s == nil {
		return nil
	}
	return s.RfConfiguraton
}

func (s *Sensor) GetLastDetectionTimestamp() *time.Time {
	if s == nil {
		return nil
	}
	return s.LastDetectionTimestamp
}

func (s *Sensor) GetFieldsOfView() []*FieldOfView {
	if s == nil {
		return nil
	}
	return s.FieldsOfView
}

func (s *Sensor) GetCameraConfiguration() *CameraConfiguration {
	if s == nil {
		return nil
	}
	return s.CameraConfiguration
}

func (s *Sensor) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *Sensor) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetSensorID sets the SensorID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Sensor) SetSensorID(sensorID *string) {
	s.SensorID = sensorID
	s.require(sensorFieldSensorID)
}

// SetOperationalState sets the OperationalState field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Sensor) SetOperationalState(operationalState *SensorOperationalState) {
	s.OperationalState = operationalState
	s.require(sensorFieldOperationalState)
}

// SetSensorType sets the SensorType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Sensor) SetSensorType(sensorType *SensorSensorType) {
	s.SensorType = sensorType
	s.require(sensorFieldSensorType)
}

// SetSensorDescription sets the SensorDescription field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Sensor) SetSensorDescription(sensorDescription *string) {
	s.SensorDescription = sensorDescription
	s.require(sensorFieldSensorDescription)
}

// SetRfConfiguraton sets the RfConfiguraton field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Sensor) SetRfConfiguraton(rfConfiguraton *RfConfiguration) {
	s.RfConfiguraton = rfConfiguraton
	s.require(sensorFieldRfConfiguraton)
}

// SetLastDetectionTimestamp sets the LastDetectionTimestamp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Sensor) SetLastDetectionTimestamp(lastDetectionTimestamp *time.Time) {
	s.LastDetectionTimestamp = lastDetectionTimestamp
	s.require(sensorFieldLastDetectionTimestamp)
}

// SetFieldsOfView sets the FieldsOfView field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Sensor) SetFieldsOfView(fieldsOfView []*FieldOfView) {
	s.FieldsOfView = fieldsOfView
	s.require(sensorFieldFieldsOfView)
}

// SetCameraConfiguration sets the CameraConfiguration field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Sensor) SetCameraConfiguration(cameraConfiguration *CameraConfiguration) {
	s.CameraConfiguration = cameraConfiguration
	s.require(sensorFieldCameraConfiguration)
}

func (s *Sensor) UnmarshalJSON(data []byte) error {
	type embed Sensor
	var unmarshaler = struct {
		embed
		LastDetectionTimestamp *internal.DateTime `json:"lastDetectionTimestamp,omitempty"`
	}{
		embed: embed(*s),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*s = Sensor(unmarshaler.embed)
	s.LastDetectionTimestamp = unmarshaler.LastDetectionTimestamp.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *Sensor) MarshalJSON() ([]byte, error) {
	type embed Sensor
	var marshaler = struct {
		embed
		LastDetectionTimestamp *internal.DateTime `json:"lastDetectionTimestamp,omitempty"`
	}{
		embed:                  embed(*s),
		LastDetectionTimestamp: internal.NewOptionalDateTime(s.LastDetectionTimestamp),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *Sensor) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

type SensorOperationalState string

const (
	SensorOperationalStateOperationalStateInvalid        SensorOperationalState = "OPERATIONAL_STATE_INVALID"
	SensorOperationalStateOperationalStateOff            SensorOperationalState = "OPERATIONAL_STATE_OFF"
	SensorOperationalStateOperationalStateNonOperational SensorOperationalState = "OPERATIONAL_STATE_NON_OPERATIONAL"
	SensorOperationalStateOperationalStateDegraded       SensorOperationalState = "OPERATIONAL_STATE_DEGRADED"
	SensorOperationalStateOperationalStateOperational    SensorOperationalState = "OPERATIONAL_STATE_OPERATIONAL"
	SensorOperationalStateOperationalStateDenied         SensorOperationalState = "OPERATIONAL_STATE_DENIED"
)

func NewSensorOperationalStateFromString(s string) (SensorOperationalState, error) {
	switch s {
	case "OPERATIONAL_STATE_INVALID":
		return SensorOperationalStateOperationalStateInvalid, nil
	case "OPERATIONAL_STATE_OFF":
		return SensorOperationalStateOperationalStateOff, nil
	case "OPERATIONAL_STATE_NON_OPERATIONAL":
		return SensorOperationalStateOperationalStateNonOperational, nil
	case "OPERATIONAL_STATE_DEGRADED":
		return SensorOperationalStateOperationalStateDegraded, nil
	case "OPERATIONAL_STATE_OPERATIONAL":
		return SensorOperationalStateOperationalStateOperational, nil
	case "OPERATIONAL_STATE_DENIED":
		return SensorOperationalStateOperationalStateDenied, nil
	}
	var t SensorOperationalState
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SensorOperationalState) Ptr() *SensorOperationalState {
	return &s
}

// The type of sensor
type SensorSensorType string

const (
	SensorSensorTypeSensorTypeInvalid     SensorSensorType = "SENSOR_TYPE_INVALID"
	SensorSensorTypeSensorTypeRadar       SensorSensorType = "SENSOR_TYPE_RADAR"
	SensorSensorTypeSensorTypeCamera      SensorSensorType = "SENSOR_TYPE_CAMERA"
	SensorSensorTypeSensorTypeTransponder SensorSensorType = "SENSOR_TYPE_TRANSPONDER"
	SensorSensorTypeSensorTypeRf          SensorSensorType = "SENSOR_TYPE_RF"
	SensorSensorTypeSensorTypeGps         SensorSensorType = "SENSOR_TYPE_GPS"
	SensorSensorTypeSensorTypePtuPos      SensorSensorType = "SENSOR_TYPE_PTU_POS"
	SensorSensorTypeSensorTypePerimeter   SensorSensorType = "SENSOR_TYPE_PERIMETER"
	SensorSensorTypeSensorTypeSonar       SensorSensorType = "SENSOR_TYPE_SONAR"
)

func NewSensorSensorTypeFromString(s string) (SensorSensorType, error) {
	switch s {
	case "SENSOR_TYPE_INVALID":
		return SensorSensorTypeSensorTypeInvalid, nil
	case "SENSOR_TYPE_RADAR":
		return SensorSensorTypeSensorTypeRadar, nil
	case "SENSOR_TYPE_CAMERA":
		return SensorSensorTypeSensorTypeCamera, nil
	case "SENSOR_TYPE_TRANSPONDER":
		return SensorSensorTypeSensorTypeTransponder, nil
	case "SENSOR_TYPE_RF":
		return SensorSensorTypeSensorTypeRf, nil
	case "SENSOR_TYPE_GPS":
		return SensorSensorTypeSensorTypeGps, nil
	case "SENSOR_TYPE_PTU_POS":
		return SensorSensorTypeSensorTypePtuPos, nil
	case "SENSOR_TYPE_PERIMETER":
		return SensorSensorTypeSensorTypePerimeter, nil
	case "SENSOR_TYPE_SONAR":
		return SensorSensorTypeSensorTypeSonar, nil
	}
	var t SensorSensorType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SensorSensorType) Ptr() *SensorSensorType {
	return &s
}

var (
	sensorsFieldSensors = big.NewInt(1 << 0)
)

// List of sensors available for an entity.
type Sensors struct {
	Sensors []*Sensor `json:"sensors,omitempty" url:"sensors,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *Sensors) GetSensors() []*Sensor {
	if s == nil {
		return nil
	}
	return s.Sensors
}

func (s *Sensors) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *Sensors) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetSensors sets the Sensors field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Sensors) SetSensors(sensors []*Sensor) {
	s.Sensors = sensors
	s.require(sensorsFieldSensors)
}

func (s *Sensors) UnmarshalJSON(data []byte) error {
	type unmarshaler Sensors
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = Sensors(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *Sensors) MarshalJSON() ([]byte, error) {
	type embed Sensors
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *Sensors) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

var (
	signalFieldFrequencyCenter           = big.NewInt(1 << 0)
	signalFieldFrequencyRange            = big.NewInt(1 << 1)
	signalFieldBandwidthHz               = big.NewInt(1 << 2)
	signalFieldSignalToNoiseRatio        = big.NewInt(1 << 3)
	signalFieldLineOfBearing             = big.NewInt(1 << 4)
	signalFieldFixed                     = big.NewInt(1 << 5)
	signalFieldEmitterNotations          = big.NewInt(1 << 6)
	signalFieldPulseWidthS               = big.NewInt(1 << 7)
	signalFieldPulseRepetitionInterval   = big.NewInt(1 << 8)
	signalFieldScanCharacteristics       = big.NewInt(1 << 9)
	signalFieldReceivedSignalStrengthDbm = big.NewInt(1 << 10)
)

// A component that describes an entity's signal characteristics.
type Signal struct {
	FrequencyCenter *Frequency      `json:"frequencyCenter,omitempty" url:"frequencyCenter,omitempty"`
	FrequencyRange  *FrequencyRange `json:"frequencyRange,omitempty" url:"frequencyRange,omitempty"`
	// Indicates the bandwidth of a signal (Hz).
	BandwidthHz *float64 `json:"bandwidthHz,omitempty" url:"bandwidthHz,omitempty"`
	// Indicates the signal to noise (SNR) of this signal.
	SignalToNoiseRatio *float64       `json:"signalToNoiseRatio,omitempty" url:"signalToNoiseRatio,omitempty"`
	LineOfBearing      *LineOfBearing `json:"lineOfBearing,omitempty" url:"lineOfBearing,omitempty"`
	Fixed              *Fixed         `json:"fixed,omitempty" url:"fixed,omitempty"`
	// Emitter notations associated with this entity.
	EmitterNotations []*EmitterNotation `json:"emitterNotations,omitempty" url:"emitterNotations,omitempty"`
	// length in time of a single pulse
	PulseWidthS *float64 `json:"pulseWidthS,omitempty" url:"pulseWidthS,omitempty"`
	// length in time between the start of two pulses
	PulseRepetitionInterval *PulseRepetitionInterval `json:"pulseRepetitionInterval,omitempty" url:"pulseRepetitionInterval,omitempty"`
	// describes how a signal is observing the environment
	ScanCharacteristics *ScanCharacteristics `json:"scanCharacteristics,omitempty" url:"scanCharacteristics,omitempty"`
	// Indicates the received signal strength (RSSI) of this signal in decibels relative to one milliwatt (dBm).
	ReceivedSignalStrengthDbm *Measurement `json:"receivedSignalStrengthDbm,omitempty" url:"receivedSignalStrengthDbm,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *Signal) GetFrequencyCenter() *Frequency {
	if s == nil {
		return nil
	}
	return s.FrequencyCenter
}

func (s *Signal) GetFrequencyRange() *FrequencyRange {
	if s == nil {
		return nil
	}
	return s.FrequencyRange
}

func (s *Signal) GetBandwidthHz() *float64 {
	if s == nil {
		return nil
	}
	return s.BandwidthHz
}

func (s *Signal) GetSignalToNoiseRatio() *float64 {
	if s == nil {
		return nil
	}
	return s.SignalToNoiseRatio
}

func (s *Signal) GetLineOfBearing() *LineOfBearing {
	if s == nil {
		return nil
	}
	return s.LineOfBearing
}

func (s *Signal) GetFixed() *Fixed {
	if s == nil {
		return nil
	}
	return s.Fixed
}

func (s *Signal) GetEmitterNotations() []*EmitterNotation {
	if s == nil {
		return nil
	}
	return s.EmitterNotations
}

func (s *Signal) GetPulseWidthS() *float64 {
	if s == nil {
		return nil
	}
	return s.PulseWidthS
}

func (s *Signal) GetPulseRepetitionInterval() *PulseRepetitionInterval {
	if s == nil {
		return nil
	}
	return s.PulseRepetitionInterval
}

func (s *Signal) GetScanCharacteristics() *ScanCharacteristics {
	if s == nil {
		return nil
	}
	return s.ScanCharacteristics
}

func (s *Signal) GetReceivedSignalStrengthDbm() *Measurement {
	if s == nil {
		return nil
	}
	return s.ReceivedSignalStrengthDbm
}

func (s *Signal) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *Signal) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetFrequencyCenter sets the FrequencyCenter field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Signal) SetFrequencyCenter(frequencyCenter *Frequency) {
	s.FrequencyCenter = frequencyCenter
	s.require(signalFieldFrequencyCenter)
}

// SetFrequencyRange sets the FrequencyRange field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Signal) SetFrequencyRange(frequencyRange *FrequencyRange) {
	s.FrequencyRange = frequencyRange
	s.require(signalFieldFrequencyRange)
}

// SetBandwidthHz sets the BandwidthHz field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Signal) SetBandwidthHz(bandwidthHz *float64) {
	s.BandwidthHz = bandwidthHz
	s.require(signalFieldBandwidthHz)
}

// SetSignalToNoiseRatio sets the SignalToNoiseRatio field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Signal) SetSignalToNoiseRatio(signalToNoiseRatio *float64) {
	s.SignalToNoiseRatio = signalToNoiseRatio
	s.require(signalFieldSignalToNoiseRatio)
}

// SetLineOfBearing sets the LineOfBearing field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Signal) SetLineOfBearing(lineOfBearing *LineOfBearing) {
	s.LineOfBearing = lineOfBearing
	s.require(signalFieldLineOfBearing)
}

// SetFixed sets the Fixed field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Signal) SetFixed(fixed *Fixed) {
	s.Fixed = fixed
	s.require(signalFieldFixed)
}

// SetEmitterNotations sets the EmitterNotations field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Signal) SetEmitterNotations(emitterNotations []*EmitterNotation) {
	s.EmitterNotations = emitterNotations
	s.require(signalFieldEmitterNotations)
}

// SetPulseWidthS sets the PulseWidthS field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Signal) SetPulseWidthS(pulseWidthS *float64) {
	s.PulseWidthS = pulseWidthS
	s.require(signalFieldPulseWidthS)
}

// SetPulseRepetitionInterval sets the PulseRepetitionInterval field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Signal) SetPulseRepetitionInterval(pulseRepetitionInterval *PulseRepetitionInterval) {
	s.PulseRepetitionInterval = pulseRepetitionInterval
	s.require(signalFieldPulseRepetitionInterval)
}

// SetScanCharacteristics sets the ScanCharacteristics field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Signal) SetScanCharacteristics(scanCharacteristics *ScanCharacteristics) {
	s.ScanCharacteristics = scanCharacteristics
	s.require(signalFieldScanCharacteristics)
}

// SetReceivedSignalStrengthDbm sets the ReceivedSignalStrengthDbm field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Signal) SetReceivedSignalStrengthDbm(receivedSignalStrengthDbm *Measurement) {
	s.ReceivedSignalStrengthDbm = receivedSignalStrengthDbm
	s.require(signalFieldReceivedSignalStrengthDbm)
}

func (s *Signal) UnmarshalJSON(data []byte) error {
	type unmarshaler Signal
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = Signal(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *Signal) MarshalJSON() ([]byte, error) {
	type embed Signal
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *Signal) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

var (
	statusFieldPlatformActivity = big.NewInt(1 << 0)
	statusFieldRole             = big.NewInt(1 << 1)
)

// Contains status of entities.
type Status struct {
	// A string that describes the activity that the entity is performing.
	//
	//	Examples include "RECONNAISSANCE", "INTERDICTION", "RETURN TO BASE (RTB)", "PREPARING FOR LAUNCH".
	PlatformActivity *string `json:"platformActivity,omitempty" url:"platformActivity,omitempty"`
	// A human-readable string that describes the role the entity is currently performing. E.g. "Team Member", "Commander".
	Role *string `json:"role,omitempty" url:"role,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *Status) GetPlatformActivity() *string {
	if s == nil {
		return nil
	}
	return s.PlatformActivity
}

func (s *Status) GetRole() *string {
	if s == nil {
		return nil
	}
	return s.Role
}

func (s *Status) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *Status) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetPlatformActivity sets the PlatformActivity field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Status) SetPlatformActivity(platformActivity *string) {
	s.PlatformActivity = platformActivity
	s.require(statusFieldPlatformActivity)
}

// SetRole sets the Role field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Status) SetRole(role *string) {
	s.Role = role
	s.require(statusFieldRole)
}

func (s *Status) UnmarshalJSON(data []byte) error {
	type unmarshaler Status
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = Status(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *Status) MarshalJSON() ([]byte, error) {
	type embed Status
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *Status) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

var (
	suppliesFieldMunitions = big.NewInt(1 << 0)
	suppliesFieldFuel      = big.NewInt(1 << 1)
)

// Represents the state of supplies associated with an entity (available but not in condition to use immediately)
type Supplies struct {
	Munitions []*Munition `json:"munitions,omitempty" url:"munitions,omitempty"`
	Fuel      []*Fuel     `json:"fuel,omitempty" url:"fuel,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *Supplies) GetMunitions() []*Munition {
	if s == nil {
		return nil
	}
	return s.Munitions
}

func (s *Supplies) GetFuel() []*Fuel {
	if s == nil {
		return nil
	}
	return s.Fuel
}

func (s *Supplies) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *Supplies) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetMunitions sets the Munitions field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Supplies) SetMunitions(munitions []*Munition) {
	s.Munitions = munitions
	s.require(suppliesFieldMunitions)
}

// SetFuel sets the Fuel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Supplies) SetFuel(fuel []*Fuel) {
	s.Fuel = fuel
	s.require(suppliesFieldFuel)
}

func (s *Supplies) UnmarshalJSON(data []byte) error {
	type unmarshaler Supplies
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = Supplies(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *Supplies) MarshalJSON() ([]byte, error) {
	type embed Supplies
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *Supplies) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

var (
	symbologyFieldMilStd2525C = big.NewInt(1 << 0)
)

// Symbology associated with an entity.
type Symbology struct {
	MilStd2525C *MilStd2525C `json:"milStd2525C,omitempty" url:"milStd2525C,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *Symbology) GetMilStd2525C() *MilStd2525C {
	if s == nil {
		return nil
	}
	return s.MilStd2525C
}

func (s *Symbology) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *Symbology) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetMilStd2525C sets the MilStd2525C field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *Symbology) SetMilStd2525C(milStd2525C *MilStd2525C) {
	s.MilStd2525C = milStd2525C
	s.require(symbologyFieldMilStd2525C)
}

func (s *Symbology) UnmarshalJSON(data []byte) error {
	type unmarshaler Symbology
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = Symbology(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *Symbology) MarshalJSON() ([]byte, error) {
	type embed Symbology
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *Symbology) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

var (
	tMat2FieldMxx = big.NewInt(1 << 0)
	tMat2FieldMxy = big.NewInt(1 << 1)
	tMat2FieldMyy = big.NewInt(1 << 2)
)

// symmetric 2d matrix only representing the upper right triangle, useful for
//
//	covariance matrices
type TMat2 struct {
	Mxx *float64 `json:"mxx,omitempty" url:"mxx,omitempty"`
	Mxy *float64 `json:"mxy,omitempty" url:"mxy,omitempty"`
	Myy *float64 `json:"myy,omitempty" url:"myy,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (t *TMat2) GetMxx() *float64 {
	if t == nil {
		return nil
	}
	return t.Mxx
}

func (t *TMat2) GetMxy() *float64 {
	if t == nil {
		return nil
	}
	return t.Mxy
}

func (t *TMat2) GetMyy() *float64 {
	if t == nil {
		return nil
	}
	return t.Myy
}

func (t *TMat2) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t *TMat2) require(field *big.Int) {
	next := new(big.Int)
	if t.explicitFields != nil {
		next.Set(t.explicitFields)
	}
	next.Or(next, field)
	t.explicitFields = next
}

// SetMxx sets the Mxx field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TMat2) SetMxx(mxx *float64) {
	t.Mxx = mxx
	t.require(tMat2FieldMxx)
}

// SetMxy sets the Mxy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TMat2) SetMxy(mxy *float64) {
	t.Mxy = mxy
	t.require(tMat2FieldMxy)
}

// SetMyy sets the Myy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TMat2) SetMyy(myy *float64) {
	t.Myy = myy
	t.require(tMat2FieldMyy)
}

func (t *TMat2) UnmarshalJSON(data []byte) error {
	type unmarshaler TMat2
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*t = TMat2(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *t)
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	t.rawJSON = json.RawMessage(data)
	return nil
}

func (t *TMat2) MarshalJSON() ([]byte, error) {
	type embed TMat2
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, t.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (t *TMat2) String() string {
	if t == nil {
		return "<nil>"
	}
	if len(t.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(t.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(t); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", t)
}

var (
	tMat3FieldMxx = big.NewInt(1 << 0)
	tMat3FieldMxy = big.NewInt(1 << 1)
	tMat3FieldMxz = big.NewInt(1 << 2)
	tMat3FieldMyy = big.NewInt(1 << 3)
	tMat3FieldMyz = big.NewInt(1 << 4)
	tMat3FieldMzz = big.NewInt(1 << 5)
)

// A symmetric 3D matrix only representing the upper right triangle, useful for covariance matrices.
type TMat3 struct {
	Mxx *float64 `json:"mxx,omitempty" url:"mxx,omitempty"`
	Mxy *float64 `json:"mxy,omitempty" url:"mxy,omitempty"`
	Mxz *float64 `json:"mxz,omitempty" url:"mxz,omitempty"`
	Myy *float64 `json:"myy,omitempty" url:"myy,omitempty"`
	Myz *float64 `json:"myz,omitempty" url:"myz,omitempty"`
	Mzz *float64 `json:"mzz,omitempty" url:"mzz,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (t *TMat3) GetMxx() *float64 {
	if t == nil {
		return nil
	}
	return t.Mxx
}

func (t *TMat3) GetMxy() *float64 {
	if t == nil {
		return nil
	}
	return t.Mxy
}

func (t *TMat3) GetMxz() *float64 {
	if t == nil {
		return nil
	}
	return t.Mxz
}

func (t *TMat3) GetMyy() *float64 {
	if t == nil {
		return nil
	}
	return t.Myy
}

func (t *TMat3) GetMyz() *float64 {
	if t == nil {
		return nil
	}
	return t.Myz
}

func (t *TMat3) GetMzz() *float64 {
	if t == nil {
		return nil
	}
	return t.Mzz
}

func (t *TMat3) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t *TMat3) require(field *big.Int) {
	next := new(big.Int)
	if t.explicitFields != nil {
		next.Set(t.explicitFields)
	}
	next.Or(next, field)
	t.explicitFields = next
}

// SetMxx sets the Mxx field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TMat3) SetMxx(mxx *float64) {
	t.Mxx = mxx
	t.require(tMat3FieldMxx)
}

// SetMxy sets the Mxy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TMat3) SetMxy(mxy *float64) {
	t.Mxy = mxy
	t.require(tMat3FieldMxy)
}

// SetMxz sets the Mxz field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TMat3) SetMxz(mxz *float64) {
	t.Mxz = mxz
	t.require(tMat3FieldMxz)
}

// SetMyy sets the Myy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TMat3) SetMyy(myy *float64) {
	t.Myy = myy
	t.require(tMat3FieldMyy)
}

// SetMyz sets the Myz field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TMat3) SetMyz(myz *float64) {
	t.Myz = myz
	t.require(tMat3FieldMyz)
}

// SetMzz sets the Mzz field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TMat3) SetMzz(mzz *float64) {
	t.Mzz = mzz
	t.require(tMat3FieldMzz)
}

func (t *TMat3) UnmarshalJSON(data []byte) error {
	type unmarshaler TMat3
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*t = TMat3(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *t)
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	t.rawJSON = json.RawMessage(data)
	return nil
}

func (t *TMat3) MarshalJSON() ([]byte, error) {
	type embed TMat3
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, t.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (t *TMat3) String() string {
	if t == nil {
		return "<nil>"
	}
	if len(t.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(t.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(t); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", t)
}

var (
	targetPriorityFieldHighValueTarget = big.NewInt(1 << 0)
	targetPriorityFieldThreat          = big.NewInt(1 << 1)
)

// The target prioritization associated with an entity.
type TargetPriority struct {
	// Describes the target priority in relation to high value target lists.
	HighValueTarget *HighValueTarget `json:"highValueTarget,omitempty" url:"highValueTarget,omitempty"`
	// Describes whether the entity should be treated as a threat
	Threat *Threat `json:"threat,omitempty" url:"threat,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (t *TargetPriority) GetHighValueTarget() *HighValueTarget {
	if t == nil {
		return nil
	}
	return t.HighValueTarget
}

func (t *TargetPriority) GetThreat() *Threat {
	if t == nil {
		return nil
	}
	return t.Threat
}

func (t *TargetPriority) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t *TargetPriority) require(field *big.Int) {
	next := new(big.Int)
	if t.explicitFields != nil {
		next.Set(t.explicitFields)
	}
	next.Or(next, field)
	t.explicitFields = next
}

// SetHighValueTarget sets the HighValueTarget field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TargetPriority) SetHighValueTarget(highValueTarget *HighValueTarget) {
	t.HighValueTarget = highValueTarget
	t.require(targetPriorityFieldHighValueTarget)
}

// SetThreat sets the Threat field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TargetPriority) SetThreat(threat *Threat) {
	t.Threat = threat
	t.require(targetPriorityFieldThreat)
}

func (t *TargetPriority) UnmarshalJSON(data []byte) error {
	type unmarshaler TargetPriority
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*t = TargetPriority(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *t)
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	t.rawJSON = json.RawMessage(data)
	return nil
}

func (t *TargetPriority) MarshalJSON() ([]byte, error) {
	type embed TargetPriority
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, t.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (t *TargetPriority) String() string {
	if t == nil {
		return "<nil>"
	}
	if len(t.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(t.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(t); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", t)
}

var (
	taskCatalogFieldTaskDefinitions = big.NewInt(1 << 0)
)

// Catalog of supported tasks.
type TaskCatalog struct {
	TaskDefinitions []*TaskDefinition `json:"taskDefinitions,omitempty" url:"taskDefinitions,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (t *TaskCatalog) GetTaskDefinitions() []*TaskDefinition {
	if t == nil {
		return nil
	}
	return t.TaskDefinitions
}

func (t *TaskCatalog) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t *TaskCatalog) require(field *big.Int) {
	next := new(big.Int)
	if t.explicitFields != nil {
		next.Set(t.explicitFields)
	}
	next.Or(next, field)
	t.explicitFields = next
}

// SetTaskDefinitions sets the TaskDefinitions field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TaskCatalog) SetTaskDefinitions(taskDefinitions []*TaskDefinition) {
	t.TaskDefinitions = taskDefinitions
	t.require(taskCatalogFieldTaskDefinitions)
}

func (t *TaskCatalog) UnmarshalJSON(data []byte) error {
	type unmarshaler TaskCatalog
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*t = TaskCatalog(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *t)
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	t.rawJSON = json.RawMessage(data)
	return nil
}

func (t *TaskCatalog) MarshalJSON() ([]byte, error) {
	type embed TaskCatalog
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, t.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (t *TaskCatalog) String() string {
	if t == nil {
		return "<nil>"
	}
	if len(t.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(t.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(t); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", t)
}

var (
	taskDefinitionFieldTaskSpecificationURL = big.NewInt(1 << 0)
)

// Defines a supported task by the task specification URL of its "Any" type.
type TaskDefinition struct {
	// Url path must be prefixed with `type.googleapis.com/`.
	TaskSpecificationURL *string `json:"taskSpecificationUrl,omitempty" url:"taskSpecificationUrl,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (t *TaskDefinition) GetTaskSpecificationURL() *string {
	if t == nil {
		return nil
	}
	return t.TaskSpecificationURL
}

func (t *TaskDefinition) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t *TaskDefinition) require(field *big.Int) {
	next := new(big.Int)
	if t.explicitFields != nil {
		next.Set(t.explicitFields)
	}
	next.Or(next, field)
	t.explicitFields = next
}

// SetTaskSpecificationURL sets the TaskSpecificationURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TaskDefinition) SetTaskSpecificationURL(taskSpecificationURL *string) {
	t.TaskSpecificationURL = taskSpecificationURL
	t.require(taskDefinitionFieldTaskSpecificationURL)
}

func (t *TaskDefinition) UnmarshalJSON(data []byte) error {
	type unmarshaler TaskDefinition
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*t = TaskDefinition(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *t)
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	t.rawJSON = json.RawMessage(data)
	return nil
}

func (t *TaskDefinition) MarshalJSON() ([]byte, error) {
	type embed TaskDefinition
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, t.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (t *TaskDefinition) String() string {
	if t == nil {
		return "<nil>"
	}
	if len(t.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(t.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(t); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", t)
}

var (
	teamFieldEntityID = big.NewInt(1 << 0)
	teamFieldMembers  = big.NewInt(1 << 1)
)

// Represents a team of agents
type Team struct {
	// Entity ID of the team
	EntityID *string  `json:"entityId,omitempty" url:"entityId,omitempty"`
	Members  []*Agent `json:"members,omitempty" url:"members,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (t *Team) GetEntityID() *string {
	if t == nil {
		return nil
	}
	return t.EntityID
}

func (t *Team) GetMembers() []*Agent {
	if t == nil {
		return nil
	}
	return t.Members
}

func (t *Team) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t *Team) require(field *big.Int) {
	next := new(big.Int)
	if t.explicitFields != nil {
		next.Set(t.explicitFields)
	}
	next.Or(next, field)
	t.explicitFields = next
}

// SetEntityID sets the EntityID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *Team) SetEntityID(entityID *string) {
	t.EntityID = entityID
	t.require(teamFieldEntityID)
}

// SetMembers sets the Members field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *Team) SetMembers(members []*Agent) {
	t.Members = members
	t.require(teamFieldMembers)
}

func (t *Team) UnmarshalJSON(data []byte) error {
	type unmarshaler Team
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*t = Team(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *t)
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	t.rawJSON = json.RawMessage(data)
	return nil
}

func (t *Team) MarshalJSON() ([]byte, error) {
	type embed Team
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, t.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (t *Team) String() string {
	if t == nil {
		return "<nil>"
	}
	if len(t.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(t.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(t); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", t)
}

var (
	threatFieldIsThreat = big.NewInt(1 << 0)
)

// Describes whether an entity is a threat or not.
type Threat struct {
	// Indicates that the entity has been determined to be a threat.
	IsThreat *bool `json:"isThreat,omitempty" url:"isThreat,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (t *Threat) GetIsThreat() *bool {
	if t == nil {
		return nil
	}
	return t.IsThreat
}

func (t *Threat) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t *Threat) require(field *big.Int) {
	next := new(big.Int)
	if t.explicitFields != nil {
		next.Set(t.explicitFields)
	}
	next.Or(next, field)
	t.explicitFields = next
}

// SetIsThreat sets the IsThreat field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *Threat) SetIsThreat(isThreat *bool) {
	t.IsThreat = isThreat
	t.require(threatFieldIsThreat)
}

func (t *Threat) UnmarshalJSON(data []byte) error {
	type unmarshaler Threat
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*t = Threat(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *t)
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	t.rawJSON = json.RawMessage(data)
	return nil
}

func (t *Threat) MarshalJSON() ([]byte, error) {
	type embed Threat
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, t.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (t *Threat) String() string {
	if t == nil {
		return "<nil>"
	}
	if len(t.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(t.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(t); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", t)
}

var (
	tleParametersFieldEphemerisType      = big.NewInt(1 << 0)
	tleParametersFieldClassificationType = big.NewInt(1 << 1)
	tleParametersFieldNoradCatID         = big.NewInt(1 << 2)
	tleParametersFieldElementSetNo       = big.NewInt(1 << 3)
	tleParametersFieldRevAtEpoch         = big.NewInt(1 << 4)
	tleParametersFieldBstar              = big.NewInt(1 << 5)
	tleParametersFieldBterm              = big.NewInt(1 << 6)
	tleParametersFieldMeanMotionDot      = big.NewInt(1 << 7)
	tleParametersFieldMeanMotionDdot     = big.NewInt(1 << 8)
	tleParametersFieldAgom               = big.NewInt(1 << 9)
)

type TleParameters struct {
	// Integer specifying TLE ephemeris type
	EphemerisType *int `json:"ephemerisType,omitempty" url:"ephemerisType,omitempty"`
	// User-defined free-text message classification/caveats of this TLE
	ClassificationType *string `json:"classificationType,omitempty" url:"classificationType,omitempty"`
	// Norad catalog number: integer up to nine digits.
	NoradCatID   *int `json:"noradCatId,omitempty" url:"noradCatId,omitempty"`
	ElementSetNo *int `json:"elementSetNo,omitempty" url:"elementSetNo,omitempty"`
	// Optional: revolution number
	RevAtEpoch *int `json:"revAtEpoch,omitempty" url:"revAtEpoch,omitempty"`
	// Drag parameter for SGP-4 in units 1 / Earth radii
	Bstar *float64 `json:"bstar,omitempty" url:"bstar,omitempty"`
	// Drag parameter for SGP4-XP in units m^2 / kg
	Bterm *float64 `json:"bterm,omitempty" url:"bterm,omitempty"`
	// First time derivative of mean motion in rev / day^2
	MeanMotionDot *float64 `json:"meanMotionDot,omitempty" url:"meanMotionDot,omitempty"`
	// Second time derivative of mean motion in rev / day^3. For use with SGP or PPT3.
	MeanMotionDdot *float64 `json:"meanMotionDdot,omitempty" url:"meanMotionDdot,omitempty"`
	// Solar radiation pressure coefficient A_gamma / m in m^2 / kg. For use with SGP4-XP.
	Agom *float64 `json:"agom,omitempty" url:"agom,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (t *TleParameters) GetEphemerisType() *int {
	if t == nil {
		return nil
	}
	return t.EphemerisType
}

func (t *TleParameters) GetClassificationType() *string {
	if t == nil {
		return nil
	}
	return t.ClassificationType
}

func (t *TleParameters) GetNoradCatID() *int {
	if t == nil {
		return nil
	}
	return t.NoradCatID
}

func (t *TleParameters) GetElementSetNo() *int {
	if t == nil {
		return nil
	}
	return t.ElementSetNo
}

func (t *TleParameters) GetRevAtEpoch() *int {
	if t == nil {
		return nil
	}
	return t.RevAtEpoch
}

func (t *TleParameters) GetBstar() *float64 {
	if t == nil {
		return nil
	}
	return t.Bstar
}

func (t *TleParameters) GetBterm() *float64 {
	if t == nil {
		return nil
	}
	return t.Bterm
}

func (t *TleParameters) GetMeanMotionDot() *float64 {
	if t == nil {
		return nil
	}
	return t.MeanMotionDot
}

func (t *TleParameters) GetMeanMotionDdot() *float64 {
	if t == nil {
		return nil
	}
	return t.MeanMotionDdot
}

func (t *TleParameters) GetAgom() *float64 {
	if t == nil {
		return nil
	}
	return t.Agom
}

func (t *TleParameters) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t *TleParameters) require(field *big.Int) {
	next := new(big.Int)
	if t.explicitFields != nil {
		next.Set(t.explicitFields)
	}
	next.Or(next, field)
	t.explicitFields = next
}

// SetEphemerisType sets the EphemerisType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TleParameters) SetEphemerisType(ephemerisType *int) {
	t.EphemerisType = ephemerisType
	t.require(tleParametersFieldEphemerisType)
}

// SetClassificationType sets the ClassificationType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TleParameters) SetClassificationType(classificationType *string) {
	t.ClassificationType = classificationType
	t.require(tleParametersFieldClassificationType)
}

// SetNoradCatID sets the NoradCatID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TleParameters) SetNoradCatID(noradCatID *int) {
	t.NoradCatID = noradCatID
	t.require(tleParametersFieldNoradCatID)
}

// SetElementSetNo sets the ElementSetNo field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TleParameters) SetElementSetNo(elementSetNo *int) {
	t.ElementSetNo = elementSetNo
	t.require(tleParametersFieldElementSetNo)
}

// SetRevAtEpoch sets the RevAtEpoch field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TleParameters) SetRevAtEpoch(revAtEpoch *int) {
	t.RevAtEpoch = revAtEpoch
	t.require(tleParametersFieldRevAtEpoch)
}

// SetBstar sets the Bstar field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TleParameters) SetBstar(bstar *float64) {
	t.Bstar = bstar
	t.require(tleParametersFieldBstar)
}

// SetBterm sets the Bterm field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TleParameters) SetBterm(bterm *float64) {
	t.Bterm = bterm
	t.require(tleParametersFieldBterm)
}

// SetMeanMotionDot sets the MeanMotionDot field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TleParameters) SetMeanMotionDot(meanMotionDot *float64) {
	t.MeanMotionDot = meanMotionDot
	t.require(tleParametersFieldMeanMotionDot)
}

// SetMeanMotionDdot sets the MeanMotionDdot field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TleParameters) SetMeanMotionDdot(meanMotionDdot *float64) {
	t.MeanMotionDdot = meanMotionDdot
	t.require(tleParametersFieldMeanMotionDdot)
}

// SetAgom sets the Agom field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TleParameters) SetAgom(agom *float64) {
	t.Agom = agom
	t.require(tleParametersFieldAgom)
}

func (t *TleParameters) UnmarshalJSON(data []byte) error {
	type unmarshaler TleParameters
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*t = TleParameters(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *t)
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	t.rawJSON = json.RawMessage(data)
	return nil
}

func (t *TleParameters) MarshalJSON() ([]byte, error) {
	type embed TleParameters
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, t.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (t *TleParameters) String() string {
	if t == nil {
		return "<nil>"
	}
	if len(t.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(t.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(t); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", t)
}

var (
	trackedFieldTrackQualityWrapper = big.NewInt(1 << 0)
	trackedFieldSensorHits          = big.NewInt(1 << 1)
	trackedFieldNumberOfObjects     = big.NewInt(1 << 2)
	trackedFieldRadarCrossSection   = big.NewInt(1 << 3)
	trackedFieldLastMeasurementTime = big.NewInt(1 << 4)
	trackedFieldLineOfBearing       = big.NewInt(1 << 5)
)

// Available for Entities that are tracked.
type Tracked struct {
	// Quality score, 0-15, nil if none
	TrackQualityWrapper *int `json:"trackQualityWrapper,omitempty" url:"trackQualityWrapper,omitempty"`
	// Sensor hits aggregation on the tracked entity.
	SensorHits *int `json:"sensorHits,omitempty" url:"sensorHits,omitempty"`
	// Estimated number of objects or units that are represented by this entity. Known as Strength in certain contexts (Link16)
	//
	//	if UpperBound == LowerBound; (strength = LowerBound)
	//	If both UpperBound and LowerBound are defined; strength is between LowerBound and UpperBound (represented as string "Strength: 4-5")
	//	If UpperBound is defined only (LowerBound unset), Strength ≤ UpperBound
	//	If LowerBound is defined only (UpperBound unset), LowerBound ≤ Strength
	//	0 indicates unset.
	NumberOfObjects *UInt32Range `json:"numberOfObjects,omitempty" url:"numberOfObjects,omitempty"`
	// The radar cross section (RCS) is a measure of how detectable an object is by radar. A large RCS indicates an object is more easily
	//
	//	detected. The unit is “decibels per square meter,” or dBsm
	RadarCrossSection *float64 `json:"radarCrossSection,omitempty" url:"radarCrossSection,omitempty"`
	// Timestamp of the latest tracking measurement for this entity.
	LastMeasurementTime *time.Time `json:"lastMeasurementTime,omitempty" url:"lastMeasurementTime,omitempty"`
	// The relative position of a track with respect to the entity that is tracking it. Used for tracks that do not yet have a 3D position.
	//
	//	For this entity (A), being tracked by some entity (B), this LineOfBearing would express a ray from B to A.
	LineOfBearing *LineOfBearing `json:"lineOfBearing,omitempty" url:"lineOfBearing,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (t *Tracked) GetTrackQualityWrapper() *int {
	if t == nil {
		return nil
	}
	return t.TrackQualityWrapper
}

func (t *Tracked) GetSensorHits() *int {
	if t == nil {
		return nil
	}
	return t.SensorHits
}

func (t *Tracked) GetNumberOfObjects() *UInt32Range {
	if t == nil {
		return nil
	}
	return t.NumberOfObjects
}

func (t *Tracked) GetRadarCrossSection() *float64 {
	if t == nil {
		return nil
	}
	return t.RadarCrossSection
}

func (t *Tracked) GetLastMeasurementTime() *time.Time {
	if t == nil {
		return nil
	}
	return t.LastMeasurementTime
}

func (t *Tracked) GetLineOfBearing() *LineOfBearing {
	if t == nil {
		return nil
	}
	return t.LineOfBearing
}

func (t *Tracked) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t *Tracked) require(field *big.Int) {
	next := new(big.Int)
	if t.explicitFields != nil {
		next.Set(t.explicitFields)
	}
	next.Or(next, field)
	t.explicitFields = next
}

// SetTrackQualityWrapper sets the TrackQualityWrapper field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *Tracked) SetTrackQualityWrapper(trackQualityWrapper *int) {
	t.TrackQualityWrapper = trackQualityWrapper
	t.require(trackedFieldTrackQualityWrapper)
}

// SetSensorHits sets the SensorHits field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *Tracked) SetSensorHits(sensorHits *int) {
	t.SensorHits = sensorHits
	t.require(trackedFieldSensorHits)
}

// SetNumberOfObjects sets the NumberOfObjects field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *Tracked) SetNumberOfObjects(numberOfObjects *UInt32Range) {
	t.NumberOfObjects = numberOfObjects
	t.require(trackedFieldNumberOfObjects)
}

// SetRadarCrossSection sets the RadarCrossSection field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *Tracked) SetRadarCrossSection(radarCrossSection *float64) {
	t.RadarCrossSection = radarCrossSection
	t.require(trackedFieldRadarCrossSection)
}

// SetLastMeasurementTime sets the LastMeasurementTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *Tracked) SetLastMeasurementTime(lastMeasurementTime *time.Time) {
	t.LastMeasurementTime = lastMeasurementTime
	t.require(trackedFieldLastMeasurementTime)
}

// SetLineOfBearing sets the LineOfBearing field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *Tracked) SetLineOfBearing(lineOfBearing *LineOfBearing) {
	t.LineOfBearing = lineOfBearing
	t.require(trackedFieldLineOfBearing)
}

func (t *Tracked) UnmarshalJSON(data []byte) error {
	type embed Tracked
	var unmarshaler = struct {
		embed
		LastMeasurementTime *internal.DateTime `json:"lastMeasurementTime,omitempty"`
	}{
		embed: embed(*t),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*t = Tracked(unmarshaler.embed)
	t.LastMeasurementTime = unmarshaler.LastMeasurementTime.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *t)
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	t.rawJSON = json.RawMessage(data)
	return nil
}

func (t *Tracked) MarshalJSON() ([]byte, error) {
	type embed Tracked
	var marshaler = struct {
		embed
		LastMeasurementTime *internal.DateTime `json:"lastMeasurementTime,omitempty"`
	}{
		embed:               embed(*t),
		LastMeasurementTime: internal.NewOptionalDateTime(t.LastMeasurementTime),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, t.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (t *Tracked) String() string {
	if t == nil {
		return "<nil>"
	}
	if len(t.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(t.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(t); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", t)
}

var (
	trackedByFieldActivelyTrackingSensors  = big.NewInt(1 << 0)
	trackedByFieldLastMeasurementTimestamp = big.NewInt(1 << 1)
)

// Describes the relationship between the entity being tracked ("tracked entity") and the entity that is
//
//	performing the tracking ("tracking entity").
type TrackedBy struct {
	// Sensor details of the tracking entity's sensors that were active and tracking the tracked entity. This may be
	//
	//	a subset of the total sensors available on the tracking entity.
	ActivelyTrackingSensors *Sensors `json:"activelyTrackingSensors,omitempty" url:"activelyTrackingSensors,omitempty"`
	// Latest time that any sensor in actively_tracking_sensors detected the tracked entity.
	LastMeasurementTimestamp *time.Time `json:"lastMeasurementTimestamp,omitempty" url:"lastMeasurementTimestamp,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (t *TrackedBy) GetActivelyTrackingSensors() *Sensors {
	if t == nil {
		return nil
	}
	return t.ActivelyTrackingSensors
}

func (t *TrackedBy) GetLastMeasurementTimestamp() *time.Time {
	if t == nil {
		return nil
	}
	return t.LastMeasurementTimestamp
}

func (t *TrackedBy) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t *TrackedBy) require(field *big.Int) {
	next := new(big.Int)
	if t.explicitFields != nil {
		next.Set(t.explicitFields)
	}
	next.Or(next, field)
	t.explicitFields = next
}

// SetActivelyTrackingSensors sets the ActivelyTrackingSensors field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TrackedBy) SetActivelyTrackingSensors(activelyTrackingSensors *Sensors) {
	t.ActivelyTrackingSensors = activelyTrackingSensors
	t.require(trackedByFieldActivelyTrackingSensors)
}

// SetLastMeasurementTimestamp sets the LastMeasurementTimestamp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TrackedBy) SetLastMeasurementTimestamp(lastMeasurementTimestamp *time.Time) {
	t.LastMeasurementTimestamp = lastMeasurementTimestamp
	t.require(trackedByFieldLastMeasurementTimestamp)
}

func (t *TrackedBy) UnmarshalJSON(data []byte) error {
	type embed TrackedBy
	var unmarshaler = struct {
		embed
		LastMeasurementTimestamp *internal.DateTime `json:"lastMeasurementTimestamp,omitempty"`
	}{
		embed: embed(*t),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*t = TrackedBy(unmarshaler.embed)
	t.LastMeasurementTimestamp = unmarshaler.LastMeasurementTimestamp.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *t)
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	t.rawJSON = json.RawMessage(data)
	return nil
}

func (t *TrackedBy) MarshalJSON() ([]byte, error) {
	type embed TrackedBy
	var marshaler = struct {
		embed
		LastMeasurementTimestamp *internal.DateTime `json:"lastMeasurementTimestamp,omitempty"`
	}{
		embed:                    embed(*t),
		LastMeasurementTimestamp: internal.NewOptionalDateTime(t.LastMeasurementTimestamp),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, t.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (t *TrackedBy) String() string {
	if t == nil {
		return "<nil>"
	}
	if len(t.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(t.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(t); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", t)
}

var (
	transponderCodesFieldMode1                      = big.NewInt(1 << 0)
	transponderCodesFieldMode2                      = big.NewInt(1 << 1)
	transponderCodesFieldMode3                      = big.NewInt(1 << 2)
	transponderCodesFieldMode4InterrogationResponse = big.NewInt(1 << 3)
	transponderCodesFieldMode5                      = big.NewInt(1 << 4)
	transponderCodesFieldModeS                      = big.NewInt(1 << 5)
	transponderCodesFieldModeCAltitudeFt            = big.NewInt(1 << 6)
)

// A message describing any transponder codes associated with Mode 1, 2, 3, 4, 5, S, C interrogations.
type TransponderCodes struct {
	// The mode 1 code assigned to military assets.
	Mode1 *int `json:"mode1,omitempty" url:"mode1,omitempty"`
	// The Mode 2 code assigned to military assets.
	Mode2 *int `json:"mode2,omitempty" url:"mode2,omitempty"`
	// The Mode 3 code assigned by ATC to the asset.
	Mode3 *int `json:"mode3,omitempty" url:"mode3,omitempty"`
	// The validity of the response from the Mode 4 interrogation.
	Mode4InterrogationResponse *TransponderCodesMode4InterrogationResponse `json:"mode4InterrogationResponse,omitempty" url:"mode4InterrogationResponse,omitempty"`
	// The Mode 5 transponder codes.
	Mode5 *Mode5 `json:"mode5,omitempty" url:"mode5,omitempty"`
	// The Mode S transponder codes.
	ModeS *ModeS `json:"modeS,omitempty" url:"modeS,omitempty"`
	// The Mode C altitude reported by the transponder in feet. Mode C provides pressure altitude in 100-foot increments up
	//
	//	to 10,000 feet MSL. Valid altitudes include 0 ft (sea level). An unset field indicates no Mode C response was received.
	ModeCAltitudeFt *int `json:"modeCAltitudeFt,omitempty" url:"modeCAltitudeFt,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (t *TransponderCodes) GetMode1() *int {
	if t == nil {
		return nil
	}
	return t.Mode1
}

func (t *TransponderCodes) GetMode2() *int {
	if t == nil {
		return nil
	}
	return t.Mode2
}

func (t *TransponderCodes) GetMode3() *int {
	if t == nil {
		return nil
	}
	return t.Mode3
}

func (t *TransponderCodes) GetMode4InterrogationResponse() *TransponderCodesMode4InterrogationResponse {
	if t == nil {
		return nil
	}
	return t.Mode4InterrogationResponse
}

func (t *TransponderCodes) GetMode5() *Mode5 {
	if t == nil {
		return nil
	}
	return t.Mode5
}

func (t *TransponderCodes) GetModeS() *ModeS {
	if t == nil {
		return nil
	}
	return t.ModeS
}

func (t *TransponderCodes) GetModeCAltitudeFt() *int {
	if t == nil {
		return nil
	}
	return t.ModeCAltitudeFt
}

func (t *TransponderCodes) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t *TransponderCodes) require(field *big.Int) {
	next := new(big.Int)
	if t.explicitFields != nil {
		next.Set(t.explicitFields)
	}
	next.Or(next, field)
	t.explicitFields = next
}

// SetMode1 sets the Mode1 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TransponderCodes) SetMode1(mode1 *int) {
	t.Mode1 = mode1
	t.require(transponderCodesFieldMode1)
}

// SetMode2 sets the Mode2 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TransponderCodes) SetMode2(mode2 *int) {
	t.Mode2 = mode2
	t.require(transponderCodesFieldMode2)
}

// SetMode3 sets the Mode3 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TransponderCodes) SetMode3(mode3 *int) {
	t.Mode3 = mode3
	t.require(transponderCodesFieldMode3)
}

// SetMode4InterrogationResponse sets the Mode4InterrogationResponse field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TransponderCodes) SetMode4InterrogationResponse(mode4InterrogationResponse *TransponderCodesMode4InterrogationResponse) {
	t.Mode4InterrogationResponse = mode4InterrogationResponse
	t.require(transponderCodesFieldMode4InterrogationResponse)
}

// SetMode5 sets the Mode5 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TransponderCodes) SetMode5(mode5 *Mode5) {
	t.Mode5 = mode5
	t.require(transponderCodesFieldMode5)
}

// SetModeS sets the ModeS field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TransponderCodes) SetModeS(modeS *ModeS) {
	t.ModeS = modeS
	t.require(transponderCodesFieldModeS)
}

// SetModeCAltitudeFt sets the ModeCAltitudeFt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TransponderCodes) SetModeCAltitudeFt(modeCAltitudeFt *int) {
	t.ModeCAltitudeFt = modeCAltitudeFt
	t.require(transponderCodesFieldModeCAltitudeFt)
}

func (t *TransponderCodes) UnmarshalJSON(data []byte) error {
	type unmarshaler TransponderCodes
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*t = TransponderCodes(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *t)
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	t.rawJSON = json.RawMessage(data)
	return nil
}

func (t *TransponderCodes) MarshalJSON() ([]byte, error) {
	type embed TransponderCodes
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, t.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (t *TransponderCodes) String() string {
	if t == nil {
		return "<nil>"
	}
	if len(t.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(t.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(t); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", t)
}

// The validity of the response from the Mode 4 interrogation.
type TransponderCodesMode4InterrogationResponse string

const (
	TransponderCodesMode4InterrogationResponseInterrogationResponseInvalid    TransponderCodesMode4InterrogationResponse = "INTERROGATION_RESPONSE_INVALID"
	TransponderCodesMode4InterrogationResponseInterrogationResponseCorrect    TransponderCodesMode4InterrogationResponse = "INTERROGATION_RESPONSE_CORRECT"
	TransponderCodesMode4InterrogationResponseInterrogationResponseIncorrect  TransponderCodesMode4InterrogationResponse = "INTERROGATION_RESPONSE_INCORRECT"
	TransponderCodesMode4InterrogationResponseInterrogationResponseNoResponse TransponderCodesMode4InterrogationResponse = "INTERROGATION_RESPONSE_NO_RESPONSE"
)

func NewTransponderCodesMode4InterrogationResponseFromString(s string) (TransponderCodesMode4InterrogationResponse, error) {
	switch s {
	case "INTERROGATION_RESPONSE_INVALID":
		return TransponderCodesMode4InterrogationResponseInterrogationResponseInvalid, nil
	case "INTERROGATION_RESPONSE_CORRECT":
		return TransponderCodesMode4InterrogationResponseInterrogationResponseCorrect, nil
	case "INTERROGATION_RESPONSE_INCORRECT":
		return TransponderCodesMode4InterrogationResponseInterrogationResponseIncorrect, nil
	case "INTERROGATION_RESPONSE_NO_RESPONSE":
		return TransponderCodesMode4InterrogationResponseInterrogationResponseNoResponse, nil
	}
	var t TransponderCodesMode4InterrogationResponse
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (t TransponderCodesMode4InterrogationResponse) Ptr() *TransponderCodesMode4InterrogationResponse {
	return &t
}

var (
	uInt32RangeFieldLowerBound = big.NewInt(1 << 0)
	uInt32RangeFieldUpperBound = big.NewInt(1 << 1)
)

type UInt32Range struct {
	LowerBound *int `json:"lowerBound,omitempty" url:"lowerBound,omitempty"`
	UpperBound *int `json:"upperBound,omitempty" url:"upperBound,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (u *UInt32Range) GetLowerBound() *int {
	if u == nil {
		return nil
	}
	return u.LowerBound
}

func (u *UInt32Range) GetUpperBound() *int {
	if u == nil {
		return nil
	}
	return u.UpperBound
}

func (u *UInt32Range) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UInt32Range) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetLowerBound sets the LowerBound field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UInt32Range) SetLowerBound(lowerBound *int) {
	u.LowerBound = lowerBound
	u.require(uInt32RangeFieldLowerBound)
}

// SetUpperBound sets the UpperBound field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UInt32Range) SetUpperBound(upperBound *int) {
	u.UpperBound = upperBound
	u.require(uInt32RangeFieldUpperBound)
}

func (u *UInt32Range) UnmarshalJSON(data []byte) error {
	type unmarshaler UInt32Range
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UInt32Range(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UInt32Range) MarshalJSON() ([]byte, error) {
	type embed UInt32Range
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *UInt32Range) String() string {
	if u == nil {
		return "<nil>"
	}
	if len(u.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(u.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(u); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", u)
}

var (
	unauthorizedErrorBodyFieldError            = big.NewInt(1 << 0)
	unauthorizedErrorBodyFieldErrorDescription = big.NewInt(1 << 1)
)

type UnauthorizedErrorBody struct {
	Error            string  `json:"error" url:"error"`
	ErrorDescription *string `json:"error_description,omitempty" url:"error_description,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (u *UnauthorizedErrorBody) GetError() string {
	if u == nil {
		return ""
	}
	return u.Error
}

func (u *UnauthorizedErrorBody) GetErrorDescription() *string {
	if u == nil {
		return nil
	}
	return u.ErrorDescription
}

func (u *UnauthorizedErrorBody) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UnauthorizedErrorBody) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetError sets the Error field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UnauthorizedErrorBody) SetError(error_ string) {
	u.Error = error_
	u.require(unauthorizedErrorBodyFieldError)
}

// SetErrorDescription sets the ErrorDescription field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UnauthorizedErrorBody) SetErrorDescription(errorDescription *string) {
	u.ErrorDescription = errorDescription
	u.require(unauthorizedErrorBodyFieldErrorDescription)
}

func (u *UnauthorizedErrorBody) UnmarshalJSON(data []byte) error {
	type unmarshaler UnauthorizedErrorBody
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UnauthorizedErrorBody(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UnauthorizedErrorBody) MarshalJSON() ([]byte, error) {
	type embed UnauthorizedErrorBody
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *UnauthorizedErrorBody) String() string {
	if u == nil {
		return "<nil>"
	}
	if len(u.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(u.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(u); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", u)
}

var (
	vec3FieldX = big.NewInt(1 << 0)
	vec3FieldY = big.NewInt(1 << 1)
	vec3FieldZ = big.NewInt(1 << 2)
)

type Vec3 struct {
	X *float64 `json:"x,omitempty" url:"x,omitempty"`
	Y *float64 `json:"y,omitempty" url:"y,omitempty"`
	Z *float64 `json:"z,omitempty" url:"z,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (v *Vec3) GetX() *float64 {
	if v == nil {
		return nil
	}
	return v.X
}

func (v *Vec3) GetY() *float64 {
	if v == nil {
		return nil
	}
	return v.Y
}

func (v *Vec3) GetZ() *float64 {
	if v == nil {
		return nil
	}
	return v.Z
}

func (v *Vec3) GetExtraProperties() map[string]interface{} {
	if v == nil {
		return nil
	}
	return v.extraProperties
}

func (v *Vec3) require(field *big.Int) {
	next := new(big.Int)
	if v.explicitFields != nil {
		next.Set(v.explicitFields)
	}
	next.Or(next, field)
	v.explicitFields = next
}

// SetX sets the X field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (v *Vec3) SetX(x *float64) {
	v.X = x
	v.require(vec3FieldX)
}

// SetY sets the Y field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (v *Vec3) SetY(y *float64) {
	v.Y = y
	v.require(vec3FieldY)
}

// SetZ sets the Z field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (v *Vec3) SetZ(z *float64) {
	v.Z = z
	v.require(vec3FieldZ)
}

func (v *Vec3) UnmarshalJSON(data []byte) error {
	type unmarshaler Vec3
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*v = Vec3(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *v)
	if err != nil {
		return err
	}
	v.extraProperties = extraProperties
	v.rawJSON = json.RawMessage(data)
	return nil
}

func (v *Vec3) MarshalJSON() ([]byte, error) {
	type embed Vec3
	var marshaler = struct {
		embed
	}{
		embed: embed(*v),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, v.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (v *Vec3) String() string {
	if v == nil {
		return "<nil>"
	}
	if len(v.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(v.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(v); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", v)
}

var (
	visualDetailsFieldRangeRings = big.NewInt(1 << 0)
)

// Visual details associated with the display of an entity in the client.
type VisualDetails struct {
	// The range rings to display around an entity.
	RangeRings *RangeRings `json:"rangeRings,omitempty" url:"rangeRings,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (v *VisualDetails) GetRangeRings() *RangeRings {
	if v == nil {
		return nil
	}
	return v.RangeRings
}

func (v *VisualDetails) GetExtraProperties() map[string]interface{} {
	if v == nil {
		return nil
	}
	return v.extraProperties
}

func (v *VisualDetails) require(field *big.Int) {
	next := new(big.Int)
	if v.explicitFields != nil {
		next.Set(v.explicitFields)
	}
	next.Or(next, field)
	v.explicitFields = next
}

// SetRangeRings sets the RangeRings field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (v *VisualDetails) SetRangeRings(rangeRings *RangeRings) {
	v.RangeRings = rangeRings
	v.require(visualDetailsFieldRangeRings)
}

func (v *VisualDetails) UnmarshalJSON(data []byte) error {
	type unmarshaler VisualDetails
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*v = VisualDetails(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *v)
	if err != nil {
		return err
	}
	v.extraProperties = extraProperties
	v.rawJSON = json.RawMessage(data)
	return nil
}

func (v *VisualDetails) MarshalJSON() ([]byte, error) {
	type embed VisualDetails
	var marshaler = struct {
		embed
	}{
		embed: embed(*v),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, v.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (v *VisualDetails) String() string {
	if v == nil {
		return "<nil>"
	}
	if len(v.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(v.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(v); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", v)
}
