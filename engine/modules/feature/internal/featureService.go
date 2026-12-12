package internal

import (
	"engine"
	"engine/modules/ecs"
	"engine/modules/feature"
	"engine/modules/translation"
	"reflect"
	"slices"

	"github.com/ogiusek/ioc/v2"
)

type Service interface {
	feature.Service

	RegisterFeatureArray(func(ecs.World) ecs.AnyComponentArray)
	RegisterRuleService(feature.RuleKey, feature.AnyRuleService)
	GetRuleService(RuleConfig) feature.AnyRuleService
	RegisterFieldService(feature.FieldKey, feature.AnyFieldService)
	GetFieldService(feature.FieldKey) feature.AnyFieldService
}

type service struct {
	engine.EngineWorld `inject:""`
	Config             Config `inject:""`
	feature.InteractionsService
	FeatureArr ecs.ComponentArray[feature.FeatureComponent]

	features map[feature.FeatureComponentKey]ecs.AnyComponentArray
	rules    map[feature.RuleKey]feature.AnyRuleService
	fields   map[feature.FieldKey]feature.AnyFieldService
}

func NewService(c ioc.Dic) Service {
	s := ioc.GetServices[*service](c)
	s.InteractionsService = NewInteractionsService(c)
	s.FeatureArr = ecs.GetComponentArray[feature.FeatureComponent](s.World())

	for _, feat := range s.Config.features {
		s.Translation().RegisterPhrase(translation.TypeWord(feat))
	}

	s.features = make(map[feature.FeatureComponentKey]ecs.AnyComponentArray)
	s.rules = make(map[feature.RuleKey]feature.AnyRuleService)
	s.fields = make(map[feature.FieldKey]feature.AnyFieldService)
	return s
}

//

func (s *service) RegisterFeatureArray(arrGetter func(ecs.World) ecs.AnyComponentArray) {
	arr := arrGetter(s.World())
	key := arr.ComponentType()
	s.features[key] = arr
}
func (s *service) RegisterFieldService(key feature.FieldKey, anyFieldService feature.AnyFieldService) {
	s.fields[key] = anyFieldService
}
func (s *service) GetFieldService(key feature.FieldKey) feature.AnyFieldService {
	return s.fields[key]
}
func (s *service) RegisterRuleService(key feature.RuleKey, anyRuleService feature.AnyRuleService) {
	s.rules[key] = anyRuleService
}
func (s *service) GetRuleService(config RuleConfig) feature.AnyRuleService {
	if config.Service == nil {
		config.Service = s.rules[config.RuleType]
	}
	return config.Service
}

//

func (s *service) Register() error {
	for _, s := range s.Config.systems {
		if err := s.Register(); err != nil {
			return err
		}
	}
	return nil
}

func (s *service) SetFeature(entity ecs.EntityID, arrNew ecs.AnyComponentArray) {
	defer s.FeatureArr.Set(entity, feature.NewFeature(arrNew.ComponentType()))
	featureComp, ok := s.FeatureArr.Get(entity)
	if !ok {
		return
	}
	arr := s.features[featureComp.FeatureType]
	arr.Remove(entity)
}

func (s *service) Features() []feature.FeatureKey {
	return slices.Clone(s.Config.features)
}

func (s *service) Validate(feat any) error {
	featureKey := reflect.TypeOf(feat)
	featureConfig, ok := s.Config.featureConfigs[featureKey]
	if !ok {
		return feature.ErrInvalidType
	}

	featureValue := reflect.ValueOf(feat)
	fields := make([]any, 0, featureKey.NumField())
	for i := range featureKey.NumField() {
		fields = append(fields, featureValue.Field(i).Interface())
		fieldConfig := featureConfig.Fields[i]
		for _, rule := range fieldConfig.Rules {
			ruleService := s.GetRuleService(rule)
			if err := ruleService.AppliesAny(rule.Rule, fields); err != nil {
				return err
			}
		}
	}
	return nil
}
