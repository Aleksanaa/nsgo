### Fixed

- A WeChat or Douyin mini game built with shaders shows its friend ranking (`miniprogram.RankingImage`): the open data context's shared canvas is drawn as a WebGL texture rather than onto the offscreen canvas the game paints its other views on, which the platforms do not allow (Fixes #3107).
