package a

import (
	"github.com/rs/zerolog/log"
	"go.uber.org/zap"
	"k8s.io/klog/v2"
)

// The arguments of every call in a method chain count.
func zerologChain(fn func() error) error {
	if err := fn(); err != nil {
		log.Error().Err(err).Msg("step failed") // want `err is logged here and returned on line 13;`
		return err
	}
	return nil
}

func zapField(logger *zap.Logger, fn func() error) error {
	if err := fn(); err != nil {
		logger.Error("step failed", zap.Error(err)) // want `err is logged here and returned on line 21;`
		return err
	}
	return nil
}

func zapSugar(logger *zap.Logger, fn func() error) error {
	if err := fn(); err != nil {
		logger.Sugar().Errorw("step failed", "err", err) // want `err is logged here and returned on line 29;`
		return err
	}
	return nil
}

func klogS(fn func() error) error {
	if err := fn(); err != nil {
		klog.ErrorS(err, "step failed") // want `err is logged here and returned on line 37;`
		return err
	}
	return nil
}

// Calls that stop the program, or build a logger, are not logging calls.

func zerologFatal(fn func() error) error {
	if err := fn(); err != nil {
		log.Fatal().Err(err).Msg("step failed")
		return err
	}
	return nil
}

func zapFatal(logger *zap.Logger, fn func() error) error {
	if err := fn(); err != nil {
		logger.Fatal("step failed", zap.Error(err))
		return err
	}
	return nil
}

func zapWith(logger *zap.Logger, fn func() error) error {
	if err := fn(); err != nil {
		logger.With(zap.Error(err))
		return err
	}
	return nil
}

func klogExit(fn func() error) error {
	if err := fn(); err != nil {
		klog.Exit(err)
		return err
	}
	return nil
}
